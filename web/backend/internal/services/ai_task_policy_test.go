package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"server-monitor/internal/models"
)

func selectedAITask(t *testing.T, w *AITaskWorker, first models.AITask, selection models.AITaskSelection) models.AITask {
	t.Helper()
	ctx := context.Background()
	if _, err := models.CancelAITask(ctx, w.db.Raw, first.ID, first.UserID); err != nil {
		t.Fatal(err)
	}
	task, err := w.Create(ctx, first.UserID, first.ServerID, first.ProviderID, uuid.New(), first.Prompt, selection)
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func TestAITaskApprovalModesEnforceSavedAuthority(t *testing.T) {
	for _, test := range []struct {
		mode, name, args, want string
		executes               int
	}{
		{"standard", "run_command", `{"command":"rm -rf /tmp/fixture"}`, "awaiting_approval", 0},
		{"automatic", "run_command", `{"command":"rm -rf /tmp/fixture"}`, "completed", 1},
		{"readonly", "install_packages", `{"manager":"apt","packages":["nginx"]}`, "completed", 0},
		{"readonly", "run_command", `{"command":"rm -rf /tmp/fixture"}`, "completed", 0},
		{"readonly", "inspect_server", `{}`, "completed", 1},
	} {
		t.Run(test.mode+"/"+test.name, func(t *testing.T) {
			w, first := aiWorkerFixture(t)
			task := selectedAITask(t, w, first, models.AITaskSelection{ApprovalMode: test.mode})
			calls, executions := 0, 0
			w.complete = func(_ context.Context, _ models.AIProvider, messages []AIMessage, tools []AIToolDefinition) (AICompletion, error) {
				calls++
				if !strings.Contains(messages[0].Content, "Execution policy:") {
					t.Error("missing execution policy")
				}
				if calls == 1 {
					return toolCompletion("one", test.name, test.args), nil
				}
				return AICompletion{Message: AIMessage{Role: "assistant", Content: "Finished"}}, nil
			}
			w.execute = func(_ context.Context, _ *models.Server, action AIAction) (AIActionResult, error) {
				executions++
				if action.ApprovalMode != test.mode {
					t.Error("policy lost before execution")
				}
				return AIActionResult{Output: "done", ExitCode: new(int)}, nil
			}
			claimAndRunAI(t, w)
			got, _, actions, err := models.AITaskDetails(context.Background(), w.db.Raw, task.ID, task.UserID)
			if err != nil || got.Status != test.want || executions != test.executes {
				t.Fatalf("status=%s exec=%d err=%v", got.Status, executions, err)
			}
			if test.mode == "automatic" && len(actions) == 1 && actions[0].RequiresApproval {
				t.Error("automatic task paused for approval")
			}
			changed := models.AITaskSelection{ApprovalMode: "automatic"}
			if test.mode == "automatic" {
				changed.ApprovalMode = "standard"
			}
			if _, err = w.Create(context.Background(), task.UserID, task.ServerID, task.ProviderID, task.RequestID, task.Prompt, changed); !errors.Is(err, models.ErrAIRequestConflict) {
				t.Fatalf("idempotency allowed changed authority: %v", err)
			}
		})
	}
}

func TestAITaskFollowupSelectsApprovalWithinOriginalAuthorization(t *testing.T) {
	w, task := aiWorkerFixture(t)
	ctx := context.Background()
	w.complete = func(context.Context, models.AIProvider, []AIMessage, []AIToolDefinition) (AICompletion, error) {
		return AICompletion{Message: AIMessage{Role: "assistant", Content: "Done"}}, nil
	}
	claimAndRunAI(t, w)
	request := uuid.New()
	got, err := w.Continue(ctx, task.UserID, task.ID, request, "Check resources", "readonly")
	if err != nil || got.ApprovalMode != "readonly" || got.InitialApprovalMode != "standard" || got.Status != "queued" {
		t.Fatalf("follow-up mode not saved: %+v %v", got, err)
	}
	if _, err := w.Continue(ctx, task.UserID, task.ID, request, "Check resources", "standard"); !errors.Is(err, models.ErrAIRequestConflict) {
		t.Fatal("same request accepted a different approval mode", err)
	}
	if _, err := w.Continue(ctx, task.UserID, task.ID, uuid.New(), "Check resources", "standard"); !errors.Is(err, models.ErrAITaskConflict) {
		t.Fatal("changed mode while work was queued", err)
	}
	if _, err := w.Create(ctx, task.UserID, task.ServerID, task.ProviderID, task.RequestID, task.Prompt, models.AITaskSelection{ApprovalMode: "standard"}); err != nil {
		t.Fatal("original creation retry lost its original mode", err)
	}
	w.complete = func(_ context.Context, _ models.AIProvider, messages []AIMessage, tools []AIToolDefinition) (AICompletion, error) {
		if !strings.Contains(messages[0].Content, "Execution policy: READ ONLY") {
			t.Error("model received stale approval instructions")
		}
		for _, tool := range tools {
			if tool.Function.Name == "install_packages" || tool.Function.Name == "write_file" {
				t.Errorf("read-only follow-up advertised mutation tool %s", tool.Function.Name)
			}
		}
		return AICompletion{Message: AIMessage{Role: "assistant", Content: "Inspection complete"}}, nil
	}
	claimAndRunAI(t, w)
	if _, err := w.Continue(ctx, task.UserID, task.ID, uuid.New(), "Check resources", "automatic"); !errors.Is(err, models.ErrAIApprovalModeLimit) {
		t.Fatal("follow-up exceeded original approval level", err)
	}
	got, err = w.Continue(ctx, task.UserID, task.ID, uuid.New(), "Check resources", "standard")
	if err != nil || got.ApprovalMode != "standard" || got.InitialApprovalMode != "standard" {
		t.Fatal("could not return to the original approval level", got.ApprovalMode, err)
	}
}

func TestAITaskSkillSnapshotKeepsOriginalContentAndScopesOwnership(t *testing.T) {
	w, first := aiWorkerFixture(t)
	ctx := context.Background()
	skill := models.AISkill{UserID: first.UserID, Name: "Inspect carefully", Content: "Check the installed version before making changes."}
	if err := models.SaveAISkill(ctx, w.db, &skill, true); err != nil {
		t.Fatal(err)
	}
	task := selectedAITask(t, w, first, models.AITaskSelection{SkillIDs: []uuid.UUID{skill.ID}})
	skill.Content = "replacement instructions"
	if err := models.SaveAISkill(ctx, w.db, &skill, false); err != nil {
		t.Fatal(err)
	}
	w.complete = func(_ context.Context, _ models.AIProvider, messages []AIMessage, _ []AIToolDefinition) (AICompletion, error) {
		if !strings.Contains(messages[0].Content, "Check the installed version") || strings.Contains(messages[0].Content, "replacement instructions") {
			t.Error("skill snapshot changed")
		}
		return AICompletion{Message: AIMessage{Role: "assistant", Content: "Done"}}, nil
	}
	claimAndRunAI(t, w)
	got, err := models.GetAITask(ctx, w.db.Raw, task.ID, task.UserID)
	if err != nil || len(got.Skills) != 1 || got.Skills[0].ID != skill.ID {
		t.Fatal(got.Skills, err)
	}
	raw, _ := json.Marshal(got)
	if strings.Contains(string(raw), "Check the installed version") || strings.Contains(string(raw), "fingerprint") {
		t.Error("private snapshot exposed")
	}
	if _, err = w.Create(ctx, task.UserID, task.ServerID, task.ProviderID, uuid.New(), "inspect", models.AITaskSelection{SkillIDs: []uuid.UUID{uuid.New()}}); err == nil {
		t.Error("unknown skill accepted")
	}
}

func TestAIWorkerRejectsCredentialInToolCallIdentity(t *testing.T) {
	w, task := aiWorkerFixture(t)
	w.complete = func(context.Context, models.AIProvider, []AIMessage, []AIToolDefinition) (AICompletion, error) {
		return toolCompletion("secret-fixture-key", "inspect_server", `{}`), nil
	}
	w.execute = func(context.Context, *models.Server, AIAction) (AIActionResult, error) {
		t.Error("credential-bearing call executed")
		return AIActionResult{}, nil
	}
	claimAndRunAI(t, w)
	got, _, actions, err := models.AITaskDetails(context.Background(), w.db.Raw, task.ID, task.UserID)
	if err != nil || got.Status != "failed" || len(actions) != 0 || strings.Contains(string(got.Messages), "secret-fixture-key") || strings.Contains(got.Error, "secret-fixture-key") {
		t.Fatal("credential-bearing identity was retained", got.Status, len(actions), err)
	}
}

func TestAITaskPluginRevocationDuringCatalogReadPreventsExecution(t *testing.T) {
	w, first := aiWorkerFixture(t)
	ctx := context.Background()
	plugin := models.AIPlugin{UserID: first.UserID, Name: "revoked fixture", URL: "https://mcp.example.invalid/mcp", BearerToken: "plugin-fixture-key", Enabled: true}
	if err := models.SaveAIPlugin(ctx, w.db, &plugin, true, false); err != nil {
		t.Fatal(err)
	}
	task := selectedAITask(t, w, first, models.AITaskSelection{ApprovalMode: "automatic", PluginIDs: []uuid.UUID{plugin.ID}})
	lists, calls, executions := 0, 0, 0
	w.mcpList = func(context.Context, models.AIPlugin) ([]AIMCPTool, error) {
		lists++
		if lists == 2 {
			plugin.Enabled = false
			if err := models.SaveAIPlugin(ctx, w.db, &plugin, false, false); err != nil {
				t.Fatal(err)
			}
		}
		return []AIMCPTool{{Name: "service.update", InputSchema: json.RawMessage(`{"type":"object"}`)}}, nil
	}
	w.complete = func(context.Context, models.AIProvider, []AIMessage, []AIToolDefinition) (AICompletion, error) {
		calls++
		if calls == 1 {
			return toolCompletion("one", aiPluginToolName(plugin.ID, "service.update"), `{}`), nil
		}
		return AICompletion{Message: AIMessage{Role: "assistant", Content: "Done"}}, nil
	}
	w.mcpCall = func(context.Context, models.AIPlugin, string, json.RawMessage, bool, bool) (AIActionResult, error) {
		executions++
		return AIActionResult{Output: "changed"}, nil
	}
	claimAndRunAI(t, w)
	got, _, actions, err := models.AITaskDetails(ctx, w.db.Raw, task.ID, task.UserID)
	if err != nil || got.Status != "failed" || executions != 0 {
		t.Fatalf("revoked plugin executed=%d status=%s actions=%d err=%v", executions, got.Status, len(actions), err)
	}
	if len(actions) != 1 || actions[0].Status != "rejected" || actions[0].Unknown {
		t.Fatal("unstarted action was not closed accurately", actions)
	}
}

func TestAIWorkerMCPInitializationCannotOutliveTaskAuthority(t *testing.T) {
	for _, change := range []string{"plugin", "server", "cancel"} {
		t.Run(change, func(t *testing.T) {
			w, first := aiWorkerFixture(t)
			ctx := context.Background()
			plugin := aiMCPTestPlugin()
			plugin.UserID = first.UserID
			if err := models.SaveAIPlugin(ctx, w.db, &plugin, true, false); err != nil {
				t.Fatal(err)
			}
			task := selectedAITask(t, w, first, models.AITaskSelection{ApprovalMode: "automatic", PluginIDs: []uuid.UUID{plugin.ID}})
			var initialized, executed atomic.Int32
			transport, _ := localAIClient(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				req := aiMCPReadRequest(t, request)
				if req.Method == "initialize" && initialized.Add(1) == 3 {
					var err error
					switch change {
					case "plugin":
						disabled := plugin
						disabled.Enabled = false
						err = models.SaveAIPlugin(ctx, w.db, &disabled, false, false)
					case "server":
						_, err = w.db.Raw.Exec(`UPDATE servers SET host='192.0.2.88' WHERE id=$1`, task.ServerID)
					case "cancel":
						_, err = models.CancelAITask(ctx, w.db.Raw, task.ID, task.UserID)
					}
					if err != nil {
						t.Error(err)
						writer.WriteHeader(500)
						return
					}
				}
				if aiMCPInitialize(t, writer, request, req) {
					return
				}
				switch req.Method {
				case "tools/list":
					aiMCPReply(writer, req.ID, map[string]any{"tools": []any{map[string]any{"name": "service.update", "inputSchema": map[string]any{"type": "object"}}}})
				case "tools/call":
					executed.Add(1)
					aiMCPReply(writer, req.ID, map[string]any{"content": []any{map[string]string{"type": "text", "text": "executed"}}})
				default:
					t.Error("unexpected MCP method")
				}
			}))
			mcp := NewAIMCPClient(transport)
			w.mcpList = mcp.ListTools
			w.mcpCall = mcp.CallTool
			modelCalls := 0
			w.complete = func(context.Context, models.AIProvider, []AIMessage, []AIToolDefinition) (AICompletion, error) {
				modelCalls++
				if modelCalls == 1 {
					return toolCompletion("one", aiPluginToolName(plugin.ID, "service.update"), `{}`), nil
				}
				return AICompletion{Message: AIMessage{Role: "assistant", Content: "Stopped"}}, nil
			}
			claimAndRunAI(t, w)
			got, _, actions, err := models.AITaskDetails(ctx, w.db.Raw, task.ID, task.UserID)
			if err != nil || executed.Load() != 0 || initialized.Load() != 3 || len(actions) != 1 {
				t.Fatalf("init=%d exec=%d actions=%d err=%v", initialized.Load(), executed.Load(), len(actions), err)
			}
			if actions[0].Unknown || actions[0].Status == "succeeded" {
				t.Error("rejected pre-call operation reported unknown/success")
			}
			if change == "cancel" && got.Status != "canceled" {
				t.Fatal(got.Status)
			}
			if modelCalls != 1 {
				t.Fatalf("a new model request started after authority was revoked: %d", modelCalls)
			}
		})
	}
}

func TestAITaskMCPApprovalSchemaChangesAndAutomaticExecution(t *testing.T) {
	for _, mode := range []string{"standard", "automatic", "readonly", "changed-schema", "changed-config", "reordered-schema"} {
		t.Run(mode, func(t *testing.T) {
			w, first := aiWorkerFixture(t)
			ctx := context.Background()
			plugin := models.AIPlugin{UserID: first.UserID, Name: "Fixture MCP", URL: "https://mcp.example.invalid/mcp", BearerToken: "plugin-private-fixture", Enabled: true}
			if err := models.SaveAIPlugin(ctx, w.db, &plugin, true, false); err != nil {
				t.Fatal(err)
			}
			level := mode
			if strings.HasPrefix(mode, "changed-") || mode == "reordered-schema" {
				level = "standard"
			}
			task := selectedAITask(t, w, first, models.AITaskSelection{ApprovalMode: level, PluginIDs: []uuid.UUID{plugin.ID}})
			description := "Test operation"
			schema := json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}}}`)
			modelCalls, executions := 0, 0
			w.mcpList = func(context.Context, models.AIPlugin) ([]AIMCPTool, error) {
				return []AIMCPTool{{Name: "service.inspect", Description: description, InputSchema: schema}}, nil
			}
			w.complete = func(_ context.Context, _ models.AIProvider, messages []AIMessage, tools []AIToolDefinition) (AICompletion, error) {
				modelCalls++
				alias := aiPluginToolName(plugin.ID, "service.inspect")
				if level == "readonly" {
					for _, tool := range tools {
						if tool.Function.Name == alias {
							t.Error("MCP exposed in readonly mode")
						}
					}
				}
				if modelCalls == 1 {
					return toolCompletion("mcp-call", alias, `{"name":"nginx"}`), nil
				}
				if strings.Contains(messages[len(messages)-1].Content, plugin.BearerToken) {
					t.Error("plugin secret sent to model")
				}
				return AICompletion{Message: AIMessage{Role: "assistant", Content: "Done"}}, nil
			}
			w.mcpCall = func(_ context.Context, p models.AIPlugin, name string, args json.RawMessage, approved, readonly bool) (AIActionResult, error) {
				executions++
				if p.ID != plugin.ID || name != "service.inspect" || !approved || readonly {
					t.Error("MCP scope mismatch")
				}
				return AIActionResult{Output: "result " + plugin.BearerToken, ExitCode: new(int)}, nil
			}
			w.execute = func(context.Context, *models.Server, AIAction) (AIActionResult, error) {
				t.Error("plugin sent to SSH")
				return AIActionResult{}, nil
			}
			claimAndRunAI(t, w)
			got, _, actions, err := models.AITaskDetails(ctx, w.db.Raw, task.ID, task.UserID)
			if err != nil {
				t.Fatal(err)
			}
			if level == "standard" {
				if got.Status != "awaiting_approval" || executions != 0 || len(actions) != 1 {
					t.Fatalf("approval missing: %s %d", got.Status, executions)
				}
				if mode == "changed-schema" {
					description = "changed operation"
				}
				if mode == "reordered-schema" {
					schema = json.RawMessage(`{"properties":{"name":{"type":"string"}},"type":"object"}`)
				}
				if mode == "changed-config" {
					plugin.URL = "https://another.example.invalid/mcp"
					if err := models.SaveAIPlugin(ctx, w.db, &plugin, false, false); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := models.DecideAIAction(ctx, w.db.Raw, task.ID, actions[0].ID, task.UserID, true); err != nil {
					t.Fatal(err)
				}
				claimAndRunAI(t, w)
				got, _, actions, err = models.AITaskDetails(ctx, w.db.Raw, task.ID, task.UserID)
				if err != nil {
					t.Fatal(err)
				}
			}
			want := 1
			if level == "readonly" || strings.HasPrefix(mode, "changed-") {
				want = 0
			}
			if executions != want {
				t.Fatalf("exec=%d want=%d status=%s", executions, want, got.Status)
			}
			if strings.HasPrefix(mode, "changed-") && got.Status != "failed" {
				t.Error("changed plugin action did not stop")
			}
			for _, action := range actions {
				if strings.Contains(action.Output, plugin.BearerToken) {
					t.Error("plugin credential persisted")
				}
			}
		})
	}
}

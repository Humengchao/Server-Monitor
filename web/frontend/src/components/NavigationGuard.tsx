import { useEffect } from 'react';
import { Button, Modal, Space, Typography } from 'antd';
import { Outlet, useBlocker, useMatches } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useAuthStore } from '../store/authStore';
import { downloadDraft, useFileSessionStore } from '../store/fileSessionStore';

export default function NavigationGuard() {
  const { t } = useTranslation();
  const { locked, draft } = useFileSessionStore();
  const inPrivateRoute = useMatches().some(match => match.id === 'private');
  const needsExpiryPrompt = useAuthStore(state => state.expired === 'prompt');
  const showExpiryPrompt = inPrivateRoute && needsExpiryPrompt;
  const blocker = useBlocker(({ currentLocation, nextLocation }) => {
    const activeExpiry = inPrivateRoute && useAuthStore.getState().expired === 'prompt';
    if (!useFileSessionStore.getState().locked && !activeExpiry) return false;
    return currentLocation.pathname !== nextLocation.pathname
      || currentLocation.search !== nextLocation.search
      || currentLocation.hash !== nextLocation.hash;
  });
  useEffect(() => {
    if (needsExpiryPrompt && !inPrivateRoute) useAuthStore.getState().continueToLogin();
  }, [needsExpiryPrompt, inPrivateRoute]);
  useEffect(() => {
    if (!locked) return;
    const guard = (event: BeforeUnloadEvent) => { event.preventDefault(); event.returnValue = ''; };
    window.addEventListener('beforeunload', guard);
    return () => window.removeEventListener('beforeunload', guard);
  }, [locked]);
  const login = () => {
    if (blocker.state === 'blocked') blocker.reset();
    useFileSessionStore.setState({ locked: false, draft: null });
    useAuthStore.getState().continueToLogin();
  };
  return <>
    <Outlet />
    <Modal open={blocker.state === 'blocked' && !showExpiryPrompt} title={t('files.discardTitle')} zIndex={2100} onCancel={() => blocker.state === 'blocked' && blocker.reset()} onOk={() => { if (blocker.state === 'blocked') blocker.proceed(); }} okText={t('files.discard')} okButtonProps={{ danger: true }}>
      {t('files.discardPrompt')}
    </Modal>
    {showExpiryPrompt && (
      <Modal
        open
        title={t('files.sessionExpired')}
        closable={false}
        keyboard={false}
        mask={{ closable: false }}
        zIndex={2200}
        footer={draft ? <Space wrap>
          <Button danger onClick={login}>{t('files.discardAndLogin')}</Button>
          <Button type="primary" onClick={() => downloadDraft(draft)}>{t('files.exportDraft')}</Button>
        </Space> : <Button type="primary" onClick={login}>{t('login.signInAgain')}</Button>}
      >
        <Typography.Paragraph>{t(draft ? 'files.sessionExpiredHint' : 'login.sessionExpiredHint')}</Typography.Paragraph>
        {draft && <Typography.Text code>{draft.path}</Typography.Text>}
      </Modal>
    )}
  </>;
}

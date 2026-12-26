import { useEffect } from 'react';
import { App, Typography } from 'antd';
import { SafetyOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { formatDateTime } from '../utils/format';

const { Text } = Typography;

// ipwho.is supports HTTPS on the free tier; the previous ip-api.com endpoint
// was HTTP-only and got blocked as mixed content on HTTPS deployments.
async function lookupIP(ip: string): Promise<string> {
  try {
    const ac = new AbortController();
    const timer = setTimeout(() => ac.abort(), 3000);
    const res = await fetch(
      `https://ipwho.is/${ip}?fields=success,country,city,connection`,
      { signal: ac.signal },
    );
    clearTimeout(timer);
    const data = await res.json();
    if (data.success) {
      const isp = data.connection?.isp || '';
      return [isp, data.country, data.city].filter(Boolean).join(' ');
    }
  } catch { /* timeout or network error */ }
  return '';
}

export function useLoginNotification() {
  const { notification } = App.useApp();
  const { t, i18n } = useTranslation();

  useEffect(() => {
    const raw = localStorage.getItem('last_login');
    if (!raw) return;
    localStorage.removeItem('last_login');

    let parsed: { ip: string; logged_at: string };
    try {
      parsed = JSON.parse(raw);
    } catch {
      return;
    }

    const { ip, logged_at } = parsed;
    const loginTime = formatDateTime(logged_at, i18n.language);

    // Helper to show/update the notification. Both calls share one key, so
    // the geolocation-enriched copy replaces the instant one instead of
    // stacking a second toast on top of it.
    const showNotification = (currentDesc: string, lastDesc: string) => {
      notification.info({
        key: 'login-info',
        title: t('notification.loginSuccess'),
        description: (
          <div style={{ whiteSpace: 'pre-line' }}>
            {currentDesc ? (
              <>
                <div><Text strong>{t('notification.currentLogin')}</Text></div>
                <div>{currentDesc}</div>
                <div style={{ marginTop: 8 }}><Text strong>{t('notification.previousLogin')}</Text></div>
              </>
            ) : (
              <div><Text strong>{t('notification.previousLogin')}</Text></div>
            )}
            <div>{lastDesc}</div>
          </div>
        ),
        icon: <SafetyOutlined style={{ color: '#4f7cff' }} />,
        placement: 'bottomRight',
        duration: 10,
      });
    };

    // Show basic notification immediately, then enrich with geolocation
    showNotification('', `${t('notification.ipLabel')} ${ip}  ${t('notification.timeLabel')} ${loginTime}`);

    const ac = new AbortController();
    const ipTimer = setTimeout(() => ac.abort(), 4000);
    fetch('https://api.ipify.org?format=json', { signal: ac.signal })
      .then((r) => r.json())
      .then(async (data) => {
        clearTimeout(ipTimer);
        const currentIP = data.ip;
        const [currentLoc, lastLoc] = await Promise.all([
          lookupIP(currentIP),
          lookupIP(ip),
        ]);
        const currentDesc = currentLoc
          ? `${t('notification.ipLabel')} ${currentIP}\n${t('notification.locationLabel')} ${currentLoc}`
          : `${t('notification.ipLabel')} ${currentIP}`;
        const lastDesc = lastLoc
          ? `${t('notification.ipLabel')} ${ip}\n${t('notification.locationLabel')} ${lastLoc}\n${t('notification.timeLabel')} ${loginTime}`
          : `${t('notification.ipLabel')} ${ip}\n${t('notification.timeLabel')} ${loginTime}`;
        if (!ac.signal.aborted) showNotification(currentDesc, lastDesc);
      })
      .catch(() => { clearTimeout(ipTimer); /* silently degrade */ });
    return () => { clearTimeout(ipTimer); ac.abort(); };
  }, [notification, t, i18n.language]);
}

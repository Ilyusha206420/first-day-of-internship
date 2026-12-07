import { useEffect, useState } from 'react';
import { api } from '../api';

export default function useAuthentication({
  page,
  authMode,
  setPage,
  setBusy,
  setError,
  setNotice,
}) {
  const [authenticated, setAuthenticated] = useState(false);
  const [sessionReady, setSessionReady] = useState(false);
  const [profile, setProfile] = useState(null);
  const [universities, setUniversities] = useState([]);

  useEffect(() => {
    let active = true;

    async function restoreSession() {
      try {
        let account;
        try {
          account = await api('/api/me');
        } catch {
          await api('/api/auth/refresh', { method: 'POST' });
          account = await api('/api/me');
        }
        if (active) {
          setProfile(account);
          setAuthenticated(true);
          setPage('menu');
        }
      } catch {
        if (active) {
          setAuthenticated(false);
        }
      } finally {
        if (active) {
          setSessionReady(true);
        }
      }
    }

    restoreSession();
    return () => {
      active = false;
    };
  }, [setPage]);

  useEffect(() => {
    if (page !== 'auth' || authMode !== 'register') {
      return undefined;
    }

    let active = true;
    api('/api/auth/universities')
      .then((result) => {
        if (active) {
          setUniversities(result.universities || []);
        }
      })
      .catch((requestError) => {
        if (active) {
          setError(requestError.message);
        }
      });

    return () => {
      active = false;
    };
  }, [page, authMode, setError]);

  async function handleAuth(form) {
    setBusy(true);
    setError('');
    setNotice('');
    try {
      if (form.mode === 'register') {
        await api('/api/auth/register', {
          method: 'POST',
          body: {
            email: form.email.trim(),
            password: form.password,
            full_name: form.fullName.trim(),
            course: Number(form.course),
            university_id: Number(form.universityID),
          },
        });
      }

      const identifier = form.mode === 'register' ? form.email : form.identifier;
      await api('/api/auth/login', {
        method: 'POST',
        body: { identifier: identifier.trim(), password: form.password },
      });
      const account = await api('/api/me');
      setProfile(account);
      setAuthenticated(true);
      setPage('menu');
      setNotice('Вы вошли в систему.');
    } catch (requestError) {
      setError(requestError.message);
      if (form.mode === 'register') {
        setNotice('Если регистрация прошла, войдите с указанными email и паролем.');
      }
    } finally {
      setBusy(false);
    }
  }

  async function logout() {
    setBusy(true);
    setError('');
    try {
      await api('/api/auth/logout', { method: 'POST' });
      setAuthenticated(false);
      setProfile(null);
      setPage('home');
      setNotice('');
      return true;
    } catch (requestError) {
      setError(requestError.message);
      return false;
    } finally {
      setBusy(false);
    }
  }

  return {
    authenticated,
    sessionReady,
    profile,
    universities,
    handleAuth,
    logout,
  };
}

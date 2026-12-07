import { useEffect, useState } from 'react';
import { api } from '../api';

export default function useAdmin({ active, setBusy, setError, setNotice }) {
  const [universities, setUniversities] = useState([]);

  async function loadUniversities() {
    const result = await api('/api/admin/universities');
    setUniversities(result.universities || []);
  }

  useEffect(() => {
    if (!active) {
      return undefined;
    }

    let mounted = true;
    api('/api/admin/universities')
      .then((result) => {
        if (mounted) {
          setUniversities(result.universities || []);
        }
      })
      .catch((requestError) => {
        if (mounted) {
          setError(requestError.message);
        }
      });

    return () => {
      mounted = false;
    };
  }, [active, setError]);

  async function createUniversity(name) {
    setBusy(true);
    setError('');
    setNotice('');
    try {
      await api('/api/admin/universities', {
        method: 'POST',
        body: { name },
      });
      await loadUniversities();
      setNotice('Вуз добавлен.');
      return true;
    } catch (requestError) {
      setError(requestError.message);
      return false;
    } finally {
      setBusy(false);
    }
  }

  async function createUser(user) {
    setBusy(true);
    setError('');
    setNotice('');
    try {
      await api('/api/admin/users', {
        method: 'POST',
        body: user,
      });
      setNotice('Пользователь создан.');
      return true;
    } catch (requestError) {
      setError(requestError.message);
      return false;
    } finally {
      setBusy(false);
    }
  }

  function reset() {
    setUniversities([]);
  }

  return { universities, createUniversity, createUser, reset };
}

import { useState } from 'react';
import { api } from '../api';

export default function useDialogHistory({ setPage, setBusy, setError }) {
  const [dialogs, setDialogs] = useState([]);
  const [selectedDialog, setSelectedDialog] = useState(null);

  async function load() {
    setBusy(true);
    setError('');
    try {
      const result = await api('/api/dialogs');
      setDialogs(result.dialogs || []);
      setSelectedDialog(null);
      setPage('history');
    } catch (requestError) {
      setError(requestError.message);
    } finally {
      setBusy(false);
    }
  }

  async function open(dialogID) {
    setBusy(true);
    setError('');
    try {
      const result = await api(`/api/dialogs/${dialogID}`);
      setSelectedDialog(result.dialog);
    } catch (requestError) {
      setError(requestError.message);
    } finally {
      setBusy(false);
    }
  }

  function reset() {
    setDialogs([]);
    setSelectedDialog(null);
  }

  return { dialogs, selectedDialog, load, open, reset };
}

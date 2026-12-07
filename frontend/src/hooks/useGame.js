import { useState } from 'react';
import { api } from '../api';

export default function useGame({ setPage, setBusy, setError, setNotice }) {
  const [choices, setChoices] = useState([]);
  const [gamePhase, setGamePhase] = useState('dialog');
  const [diagnoses, setDiagnoses] = useState([]);
  const [turns, setTurns] = useState([]);
  const [assessmentCatalog, setAssessmentCatalog] = useState([]);
  const [assessmentCatalogLoaded, setAssessmentCatalogLoaded] = useState(false);
  const [selectedTests, setSelectedTests] = useState([]);
  const [activeTestResult, setActiveTestResult] = useState(null);

  function reset() {
    setChoices([]);
    setGamePhase('dialog');
    setDiagnoses([]);
    setTurns([]);
    setAssessmentCatalog([]);
    setAssessmentCatalogLoaded(false);
    setSelectedTests([]);
    setActiveTestResult(null);
  }

  async function startGame() {
    setBusy(true);
    setError('');
    try {
      const result = await api('/api/game/start', { method: 'POST' });
      setChoices(result.choices || result.nodes || []);
      setGamePhase('dialog');
      setDiagnoses([]);
      setTurns([]);
      setAssessmentCatalog([]);
      setAssessmentCatalogLoaded(false);
      setSelectedTests([]);
      setActiveTestResult(null);
      setPage('game');
    } catch (requestError) {
      setError(requestError.message);
    } finally {
      setBusy(false);
    }
  }

  async function move(choice) {
    setBusy(true);
    setError('');
    try {
      const result = await api('/api/game/move', {
        method: 'POST',
        body: { choice: choice.id },
      });
      setTurns([{ replies: result.nodes || [] }]);
      setChoices(result.choices || []);
      setGamePhase(result.phase || 'dialog');
      if (result.phase === 'tests') {
        setAssessmentCatalogLoaded(false);
        try {
          const catalog = await api('/api/tests');
          if (!Array.isArray(catalog.tests) || catalog.tests.length === 0) {
            throw new Error('Для выбранного сценария не настроен каталог тестов.');
          }
          setAssessmentCatalog(catalog.tests);
          setAssessmentCatalogLoaded(true);
        } catch (requestError) {
          setAssessmentCatalogLoaded(true);
          throw requestError;
        }
      } else if (result.phase === 'diagnosis') {
        const available = await api('/api/game/diagnoses');
        setDiagnoses(available.diagnoses || []);
      }
    } catch (requestError) {
      setError(requestError.message);
    } finally {
      setBusy(false);
    }
  }

  async function selectTest(testID) {
    setBusy(true);
    setError('');
    try {
      const result = await api('/api/game/tests', {
        method: 'POST',
        body: { test_id: testID },
      });
      setSelectedTests((current) => [...current, result.test]);
      setActiveTestResult(result.test);
    } catch (requestError) {
      setError(requestError.message);
    } finally {
      setBusy(false);
    }
  }

  async function startEnding() {
    setBusy(true);
    setError('');
    try {
      const result = await api('/api/game/ending', { method: 'POST' });
      setChoices(result.choices || result.nodes || []);
      setGamePhase(result.phase || 'ending');
      setTurns([]);
    } catch (requestError) {
      setError(requestError.message);
    } finally {
      setBusy(false);
    }
  }

  async function selectDiagnosis(diagnosisID) {
    setBusy(true);
    setError('');
    try {
      await api('/api/game/diagnosis', {
        method: 'POST',
        body: { diagnosis_id: diagnosisID },
      });
      reset();
      setPage('menu');
      setNotice('Выбор сохранён.');
    } catch (requestError) {
      setError(requestError.message);
    } finally {
      setBusy(false);
    }
  }

  return {
    choices,
    gamePhase,
    diagnoses,
    turns,
    assessmentCatalog,
    assessmentCatalogLoaded,
    selectedTests,
    activeTestResult,
    startGame,
    move,
    selectTest,
    startEnding,
    selectDiagnosis,
    showNextTest: () => setActiveTestResult(null),
    reset,
  };
}

import { useState } from 'react';
import AdminScreen from './screens/AdminScreen';
import AuthScreen from './screens/AuthScreen';
import GameScreen from './screens/GameScreen';
import HistoryScreen from './screens/HistoryScreen';
import MenuScreen from './screens/MenuScreen';
import WelcomeScreen from './screens/WelcomeScreen';
import useAdmin from './hooks/useAdmin';
import useAuthentication from './hooks/useAuthentication';
import useDialogHistory from './hooks/useDialogHistory';
import useGame from './hooks/useGame';

function App() {
  const [page, setPage] = useState('home');
  const [authMode, setAuthMode] = useState('login');
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const authentication = useAuthentication({
    page,
    authMode,
    setPage,
    setBusy,
    setError,
    setNotice,
  });
  const { profile } = authentication;
  const isAdmin = profile?.role === 'admin';
  const isReader = profile?.role === 'reader';
  const admin = useAdmin({
    active: page === 'admin' && isAdmin,
    setBusy,
    setError,
    setNotice,
  });
  const game = useGame({ setPage, setBusy, setError, setNotice });
  const history = useDialogHistory({ setPage, setBusy, setError });

  async function logout() {
    if (await authentication.logout()) {
      game.reset();
      history.reset();
      admin.reset();
    }
  }

  function showWelcomePage(mode) {
    setAuthMode(mode);
    setPage('auth');
    setError('');
  }

  if (!authentication.sessionReady) {
    return null;
  }

  if (!authentication.authenticated) {
    if (page === 'auth') {
      return (
        <AuthScreen
          mode={authMode}
          universities={authentication.universities}
          busy={busy}
          error={error}
          notice={notice}
          onBack={() => {
            setPage('home');
            setError('');
          }}
          onSubmit={authentication.handleAuth}
        />
      );
    }

    return (
      <WelcomeScreen
        error={error}
        onLogin={() => showWelcomePage('login')}
        onRegister={() => showWelcomePage('register')}
      />
    );
  }

  return (
    <main>
      <header>
        <h1>Первый день</h1>
        <nav aria-label="Основное меню">
          <button onClick={() => setPage('menu')} type="button">Главная</button>
          <button disabled={busy} onClick={logout} type="button">Выйти</button>
        </nav>
      </header>

      {page === 'menu' && (
        <MenuScreen
          isReader={isReader}
          isAdmin={isAdmin}
          busy={busy}
          onStartGame={game.startGame}
          onHistory={history.load}
          onAdmin={() => {
            setPage('admin');
            setNotice('');
            setError('');
          }}
        />
      )}
      {page === 'game' && (
        <GameScreen
          gamePhase={game.gamePhase}
          choices={game.choices}
          diagnoses={game.diagnoses}
          turns={game.turns}
          assessmentCatalog={game.assessmentCatalog}
          assessmentCatalogLoaded={game.assessmentCatalogLoaded}
          selectedTests={game.selectedTests}
          activeTestResult={game.activeTestResult}
          busy={busy}
          error={error}
          onMove={game.move}
          onAssessment={game.selectTest}
          onStartEnding={game.startEnding}
          onDiagnosis={game.selectDiagnosis}
          onNext={game.showNextTest}
          onRestart={game.startGame}
        />
      )}
      {page === 'history' && (
        <HistoryScreen
          dialogs={history.dialogs}
          selectedDialog={history.selectedDialog}
          showSymptomComplex={isAdmin || isReader}
          busy={busy}
          onOpenDialog={history.open}
        />
      )}
      {page === 'admin' && isAdmin && (
        <AdminScreen
          universities={admin.universities}
          busy={busy}
          onCreateUniversity={admin.createUniversity}
          onCreateUser={admin.createUser}
        />
      )}

      <p aria-live="polite" role="status">{notice}</p>
      <p aria-live="polite" role="alert">{error}</p>
    </main>
  );
}

export default App;

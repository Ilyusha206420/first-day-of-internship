function WelcomeScreen({ onLogin, onRegister, error }) {
  return (
    <main>
      <h1>Первый день</h1>
      <button onClick={onLogin} type="button">Войти</button>
      <button onClick={onRegister} type="button">Регистрация</button>
      <p aria-live="polite" role="alert">{error}</p>
    </main>
  );
}

export default WelcomeScreen;

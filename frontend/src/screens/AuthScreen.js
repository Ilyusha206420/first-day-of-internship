import { useState } from 'react';

function AuthScreen({ mode, universities, busy, error, notice, onBack, onSubmit }) {
  const [identifier, setIdentifier] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [fullName, setFullName] = useState('');
  const [course, setCourse] = useState('');
  const [universityID, setUniversityID] = useState('');
  const registering = mode === 'register';

  function submit(event) {
    event.preventDefault();
    onSubmit({
      mode,
      identifier,
      email,
      password,
      fullName,
      course,
      universityID,
    });
  }

  return (
    <main>
      <button onClick={onBack} type="button">На главную</button>
      <h1>{registering ? 'Создать аккаунт' : 'Войти'}</h1>
      <form onSubmit={submit}>
        {registering ? (
          <>
            <p>
              <label>
                ФИО
                <br />
                <input required value={fullName} onChange={(event) => setFullName(event.target.value)} />
              </label>
            </p>
            <p>
              <label>
                Email
                <br />
                <input
                  autoComplete="email"
                  required
                  type="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                />
              </label>
            </p>
            <p>
              <label>
                Вуз
                <br />
                <select required value={universityID} onChange={(event) => setUniversityID(event.target.value)}>
                  <option value="">Выберите вуз</option>
                  {universities.map((university) => (
                    <option key={university.ID || university.id} value={university.ID || university.id}>
                      {university.Name || university.name}
                    </option>
                  ))}
                </select>
              </label>
            </p>
            <p>
              <label>
                Курс
                <br />
                <input
                  min="1"
                  required
                  type="number"
                  value={course}
                  onChange={(event) => setCourse(event.target.value)}
                />
              </label>
            </p>
          </>
        ) : (
          <p>
            <label>
              Email или имя пользователя
              <br />
              <input
                autoComplete="username"
                required
                value={identifier}
                onChange={(event) => setIdentifier(event.target.value)}
              />
            </label>
          </p>
        )}
        <p>
          <label>
            Пароль
            <br />
            <input
              autoComplete={registering ? 'new-password' : 'current-password'}
              minLength={registering ? 8 : undefined}
              required
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
          </label>
        </p>
        <button disabled={busy || (registering && universities.length === 0)} type="submit">
          {busy ? 'Подождите…' : registering ? 'Зарегистрироваться' : 'Войти'}
        </button>
      </form>
      {registering && universities.length === 0 && (
        <p>Пока нет доступных вузов. Попросите администратора добавить вуз.</p>
      )}
      <p aria-live="polite" role="status">{notice}</p>
      <p aria-live="polite" role="alert">{error}</p>
    </main>
  );
}

export default AuthScreen;

import { useState } from 'react';

function AdminScreen({ universities, busy, onCreateUniversity, onCreateUser }) {
  const [newUniversity, setNewUniversity] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [role, setRole] = useState('reader');
  const [fullName, setFullName] = useState('');
  const [course, setCourse] = useState('');
  const [universityID, setUniversityID] = useState('');

  async function createUniversity(event) {
    event.preventDefault();
    if (await onCreateUniversity(newUniversity.trim())) {
      setNewUniversity('');
    }
  }

  async function createUser(event) {
    event.preventDefault();
    const created = await onCreateUser({
      email: email.trim(),
      password,
      role,
      full_name: fullName.trim(),
      course: Number(course),
      university_id: Number(universityID),
    });
    if (created) {
      setEmail('');
      setPassword('');
      setFullName('');
      setCourse('');
    }
  }

  return (
    <section>
      <h2>Управление</h2>
      <h3>Вузы</h3>
      <ul>
        {universities.map((university) => (
          <li key={university.ID || university.id}>
            {university.Name || university.name} (ID: {university.ID || university.id})
          </li>
        ))}
      </ul>
      <form onSubmit={createUniversity}>
        <label>
          Добавить вуз
          <br />
          <input required value={newUniversity} onChange={(event) => setNewUniversity(event.target.value)} />
        </label>
        <button disabled={busy} type="submit">Добавить вуз</button>
      </form>

      <h3>Создать пользователя</h3>
      <form onSubmit={createUser}>
        <p>
          <label>Email<br /><input autoComplete="email" required type="email" value={email} onChange={(event) => setEmail(event.target.value)} /></label>
        </p>
        <p>
          <label>Пароль<br /><input autoComplete="new-password" minLength="8" required type="password" value={password} onChange={(event) => setPassword(event.target.value)} /></label>
        </p>
        <p>
          <label>ФИО<br /><input required value={fullName} onChange={(event) => setFullName(event.target.value)} /></label>
        </p>
        <p>
          <label>Курс<br /><input min="1" required type="number" value={course} onChange={(event) => setCourse(event.target.value)} /></label>
        </p>
        <p>
          <label>
            Роль<br />
            <select value={role} onChange={(event) => setRole(event.target.value)}>
              <option value="reader">Читатель истории</option>
              <option value="player">Пользователь</option>
            </select>
          </label>
        </p>
        <p>
          <label>
            Вуз<br />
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
        <button disabled={busy || universities.length === 0} type="submit">Создать</button>
      </form>
    </section>
  );
}

export default AdminScreen;

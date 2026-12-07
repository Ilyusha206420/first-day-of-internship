function MenuScreen({ isReader, isAdmin, busy, onStartGame, onHistory, onAdmin }) {
  return (
    <section>
      {!isReader && (
        <button disabled={busy} onClick={onStartGame} type="button">Начать диалог</button>
      )}
      <button disabled={busy} onClick={onHistory} type="button">
        {isAdmin || isReader ? 'История диалогов' : 'Мои диалоги'}
      </button>
      {isAdmin && <button onClick={onAdmin} type="button">Управление</button>}
    </section>
  );
}

export default MenuScreen;

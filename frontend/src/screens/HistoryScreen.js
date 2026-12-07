import AssessmentResult from '../AssessmentResult';

function speakerLabel(speaker) {
  if (speaker === 'player') {
    return 'Вы';
  }
  if (speaker === 'npc') {
    return 'NPC';
  }
  return speaker;
}

function HistoryScreen({
  dialogs,
  selectedDialog,
  showSymptomComplex,
  busy,
  onOpenDialog,
}) {
  return (
    <section>
      <h2>История диалогов</h2>
      {dialogs.length === 0 ? (
        <p>Диалогов пока нет.</p>
      ) : (
        <ul>
          {dialogs.map((dialog) => (
            <li key={dialog.id}>
              <button disabled={busy} onClick={() => onOpenDialog(dialog.id)} type="button">
                {dialog.full_name || 'Пользователь'} · курс {dialog.course || '—'} ·{' '}
                {new Date(dialog.started_at).toLocaleString()}
              </button>
            </li>
          ))}
        </ul>
      )}
      {selectedDialog && (
        <article>
          <h3>{selectedDialog.full_name || 'Диалог'} · курс {selectedDialog.course || '—'}</h3>
          {showSymptomComplex && (
            <p>
              Симптомокомплекс: {selectedDialog.symptom_complex_title || selectedDialog.symptom_complex_id || '—'}
            </p>
          )}
          <p>
            Ваш выбор: {selectedDialog.diagnosis_title || selectedDialog.diagnosis_id || 'не указан'}
          </p>
          <div>
            {(selectedDialog.messages || []).map((message) => (
              <div key={message.step}>
                <strong>{speakerLabel(message.speaker)}: </strong>
                {message.content}
              </div>
            ))}
          </div>
          {(selectedDialog.tests || []).map((test) => (
            <AssessmentResult key={test.id} test={test} />
          ))}
        </article>
      )}
    </section>
  );
}

export default HistoryScreen;

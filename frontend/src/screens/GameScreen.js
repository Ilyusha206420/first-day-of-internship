import AssessmentResult from '../AssessmentResult';

function GameScreen({
  gamePhase,
  choices,
  diagnoses,
  turns,
  assessmentCatalog,
  assessmentCatalogLoaded,
  selectedTests,
  activeTestResult,
  busy,
  error,
  onMove,
  onAssessment,
  onStartEnding,
  onDiagnosis,
  onNext,
  onRestart,
}) {
  return (
    <section>
      <div>
        {turns.map((turn, index) => (
          <div key={index}>
            {turn.replies.map((reply) => <p key={reply.id}>{reply.content}</p>)}
          </div>
        ))}
      </div>
      {(gamePhase === 'dialog' || gamePhase === 'ending') && choices.length > 0 ? (
        <div>
          {choices.map((choice) => (
            <div key={choice.id}>
              <button disabled={busy} onClick={() => onMove(choice)} type="button">{choice.content}</button>
            </div>
          ))}
        </div>
      ) : gamePhase === 'tests' ? (
        <section>
          {activeTestResult ? (
            <>
              <AssessmentResult test={activeTestResult} />
              <button disabled={busy} onClick={onNext} type="button">Далее</button>
            </>
          ) : (
            <>
              {!assessmentCatalogLoaded ? (
                <p>Загрузка тестов…</p>
              ) : assessmentCatalog.length === 0 ? (
                <p role="alert">{error || 'Не удалось загрузить каталог тестов.'}</p>
              ) : (
                <>
                  <h2>Тесты</h2>
                  {assessmentCatalog
                    .filter((test) => !selectedTests.some((selected) => selected.id === test.id))
                    .map((test) => (
                      <p key={test.id}>
                        <button disabled={busy} onClick={() => onAssessment(test.id)} type="button">
                          {test.title} — {test.category}
                        </button>
                      </p>
                    ))}
                </>
              )}
              <button disabled={busy} onClick={onStartEnding} type="button">Далее</button>
            </>
          )}
        </section>
      ) : gamePhase === 'diagnosis' ? (
        <section>
          <h2>Выберите симптомокомплекс</h2>
          {diagnoses.map((diagnosis) => (
            <p key={diagnosis.id}>
              <button disabled={busy} onClick={() => onDiagnosis(diagnosis.id)} type="button">
                {diagnosis.title}
              </button>
            </p>
          ))}
        </section>
      ) : null}
      <button disabled={busy} onClick={onRestart} type="button">Начать сначала</button>
    </section>
  );
}

export default GameScreen;

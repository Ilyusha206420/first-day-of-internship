import { render, screen } from '@testing-library/react';
import GameScreen from './GameScreen';

test('does not render a completion heading during the ending phase', () => {
  render(
    <GameScreen
      gamePhase="ending"
      choices={[{ id: 1, content: 'Закончить приём' }]}
      diagnoses={[]}
      turns={[]}
      assessmentCatalog={[]}
      assessmentCatalogLoaded
      selectedTests={[]}
      activeTestResult={null}
      busy={false}
      error=""
      onMove={() => {}}
      onAssessment={() => {}}
      onStartEnding={() => {}}
      onDiagnosis={() => {}}
      onNext={() => {}}
      onRestart={() => {}}
    />,
  );

  expect(screen.queryByRole('heading', { name: 'Завершение диалога' })).toBeNull();
});

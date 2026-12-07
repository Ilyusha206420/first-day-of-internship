import { render, screen } from '@testing-library/react';
import HistoryScreen from './HistoryScreen';

const dialog = {
  id: 1,
  full_name: 'Имя',
  course: 1,
  symptom_complex_id: 'complex-a',
  symptom_complex_title: 'Симптомокомплекс A',
  diagnosis_title: 'Выбор игрока',
  messages: [],
  tests: [],
};

function renderHistory(showSymptomComplex) {
  return render(
    <HistoryScreen
      dialogs={[dialog]}
      selectedDialog={dialog}
      showSymptomComplex={showSymptomComplex}
      busy={false}
      onOpenDialog={() => {}}
    />,
  );
}

test('hides the assigned symptom complex from regular players', () => {
  renderHistory(false);

  expect(screen.queryByText(/Симптомокомплекс:/)).toBeNull();
  expect(screen.getByText('Ваш выбор: Выбор игрока')).toBeTruthy();
});

test('shows the assigned symptom complex to privileged history viewers', () => {
  renderHistory(true);

  expect(screen.getByText('Симптомокомплекс: Симптомокомплекс A')).toBeTruthy();
});

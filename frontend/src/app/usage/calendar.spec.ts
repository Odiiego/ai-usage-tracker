import { buildCalendar } from './calendar';

describe('buildCalendar', () => {
  it('coloca cada dia do ano na semana e no dia da semana certos', () => {
    const weeks = buildCalendar(2026, []);
    const days = weeks.flat().filter((cell) => cell !== null);

    expect(days.length).toBe(365);
    // 1º de janeiro de 2026 é uma quinta-feira.
    expect(weeks[0].slice(0, 5).map((cell) => cell?.date)).toEqual([
      undefined,
      undefined,
      undefined,
      undefined,
      '2026-01-01',
    ]);
  });

  it('pinta mais forte o dia com mais eventos', () => {
    const cells = buildCalendar(2026, [
      { date: '2026-03-01', events: 8, cost_usd: 4 },
      { date: '2026-03-02', events: 1, cost_usd: 1 },
    ]).flat();
    const level = (date: string) => cells.find((cell) => cell?.date === date)?.level;

    expect(level('2026-03-01')).toBe(4);
    expect(level('2026-03-02')).toBe(1);
    expect(level('2026-03-03')).toBe(0);
  });
});

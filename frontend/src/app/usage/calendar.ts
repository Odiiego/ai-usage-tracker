import { DayActivity } from './usage.models';

export interface Cell {
  date: string;
  events: number;
  cost_usd: number;
  level: 0 | 1 | 2 | 3 | 4;
}

/**
 * Monta o ano em semanas (colunas) de domingo a sábado (linhas), como o
 * gráfico de contribuições. null é um espaço antes ou depois do ano.
 */
export function buildCalendar(year: number, days: DayActivity[]): (Cell | null)[][] {
  const byDate = new Map(days.map((day) => [day.date, day]));
  const max = Math.max(1, ...days.map((day) => day.events));

  // Datas em UTC para o fuso do navegador não deslocar os dias.
  const date = new Date(Date.UTC(year, 0, 1));
  const cells: (Cell | null)[] = Array(date.getUTCDay()).fill(null);

  while (date.getUTCFullYear() === year) {
    const iso = date.toISOString().slice(0, 10);
    const day = byDate.get(iso);
    const events = day?.events ?? 0;
    cells.push({
      date: iso,
      events,
      cost_usd: day?.cost_usd ?? 0,
      // 0 é sem uso; de 1 a 4 é proporcional ao dia mais movimentado.
      level: Math.ceil((events / max) * 4) as Cell['level'],
    });
    date.setUTCDate(date.getUTCDate() + 1);
  }

  const weeks: (Cell | null)[][] = [];
  for (let start = 0; start < cells.length; start += 7) {
    weeks.push(cells.slice(start, start + 7));
  }
  return weeks;
}

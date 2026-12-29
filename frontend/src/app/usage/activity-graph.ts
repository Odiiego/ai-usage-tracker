import { Component, computed, input } from '@angular/core';

import { Cell, buildCalendar } from './calendar';
import { Activity } from './usage.models';

const MONTHS = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez'];

@Component({
  selector: 'app-activity-graph',
  template: `
    <section class="panel">
      <h2>Atividade em {{ activity().year }}</h2>
      <p class="hint">
        {{ total() }} eventos no ano. Passe o mouse em um dia para ver os detalhes.
      </p>

      <div
        class="heatmap"
        role="img"
        [attr.aria-label]="total() + ' eventos em ' + activity().year"
      >
        @for (week of weeks(); track $index) {
          <div class="week">
            <small>{{ monthStarting(week) }}</small>
            @for (cell of week; track $index) {
              @if (cell) {
                <span class="day" [attr.data-level]="cell.level" [title]="describe(cell)"></span>
              } @else {
                <span class="day blank"></span>
              }
            }
          </div>
        }
      </div>

      <div class="legend">
        Menos
        @for (level of [0, 1, 2, 3, 4]; track level) {
          <span class="day" [attr.data-level]="level"></span>
        }
        Mais
      </div>
    </section>
  `,
})
export class ActivityGraph {
  readonly activity = input.required<Activity>();

  protected readonly weeks = computed(() =>
    buildCalendar(Number(this.activity().year), this.activity().days),
  );
  protected readonly total = computed(() =>
    this.activity().days.reduce((sum, day) => sum + day.events, 0),
  );

  /** Nome do mês na coluna em que ele começa. */
  protected monthStarting(week: (Cell | null)[]): string {
    const first = week.find((cell) => cell?.date.endsWith('-01'));
    return first ? MONTHS[Number(first.date.slice(5, 7)) - 1] : '';
  }

  protected describe(cell: Cell): string {
    const date = cell.date.split('-').reverse().join('/');
    const cost = cell.cost_usd.toLocaleString('pt-BR', { style: 'currency', currency: 'USD' });
    return `${date}: ${cell.events} evento(s), ${cost}`;
  }
}

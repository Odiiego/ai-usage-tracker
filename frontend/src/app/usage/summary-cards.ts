import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input } from '@angular/core';

import { Summary } from './usage.models';

@Component({
  selector: 'app-summary-cards',
  imports: [CurrencyPipe, DatePipe, DecimalPipe],
  template: `
    <section class="cards">
      <article>
        <h2>Custo total</h2>
        <p>{{ summary().total_cost_usd | currency: 'USD' }}</p>
      </article>
      <article>
        <h2>Total de eventos</h2>
        <p>{{ summary().total_events | number }}</p>
      </article>
      <article>
        <h2>Última atividade no mês</h2>
        <p>
          @if (summary().last_activity; as last) {
            {{ last | date: 'dd/MM/yyyy HH:mm' : 'UTC' }} UTC
          } @else {
            Sem atividade
          }
        </p>
      </article>
    </section>
  `,
})
export class SummaryCards {
  readonly summary = input.required<Summary>();
}

import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { Summary, Tool } from './usage.models';

const UNITS: Record<Tool, string> = {
  devin: 'ACUs',
  copilot: 'requisições',
  bedrock: 'tokens',
};

@Component({
  selector: 'app-tool-table',
  imports: [CurrencyPipe, DecimalPipe],
  template: `
    <h2>Por ferramenta</h2>
    <table>
      <thead>
        <tr>
          <th>Ferramenta</th>
          <th>Quantidade</th>
          <th>Custo</th>
          <th>Eventos</th>
        </tr>
      </thead>
      <tbody>
        @for (row of rows(); track row.tool) {
          <tr>
            <td>{{ row.tool }}</td>
            <td>{{ row.quantity | number }} {{ row.unit }}</td>
            <td>{{ row.cost_usd | currency: 'USD' }}</td>
            <td>{{ row.events }}</td>
          </tr>
        }
      </tbody>
    </table>
  `,
})
export class ToolTable {
  readonly byTool = input.required<Summary['by_tool']>();

  protected readonly rows = computed(() =>
    (Object.keys(UNITS) as Tool[]).map((tool) => ({
      tool,
      unit: UNITS[tool],
      ...this.byTool()[tool],
    })),
  );
}

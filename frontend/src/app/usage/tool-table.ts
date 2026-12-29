import { CurrencyPipe, DecimalPipe, PercentPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { Summary, Tool } from './usage.models';

const UNITS: Record<Tool, string> = {
  devin: 'ACUs',
  copilot: 'requisições',
  bedrock: 'tokens',
};

@Component({
  selector: 'app-tool-table',
  imports: [CurrencyPipe, DecimalPipe, PercentPipe],
  template: `
    <section class="panel">
      <h2>Por ferramenta</h2>
      <table>
        <thead>
          <tr>
            <th>Ferramenta</th>
            <th>Quantidade</th>
            <th>Custo</th>
            <th>Participação no custo</th>
            <th>Eventos</th>
          </tr>
        </thead>
        <tbody>
          @for (row of rows(); track row.tool) {
            <tr>
              <td>{{ row.tool }}</td>
              <td>{{ row.quantity | number }} {{ row.unit }}</td>
              <td>{{ row.cost_usd | currency: 'USD' }}</td>
              <td>
                <div class="share">
                  <span class="bar"><span [style.width.%]="row.share * 100"></span></span>
                  {{ row.share | percent: '1.0-0' }}
                </div>
              </td>
              <td>{{ row.events | number }}</td>
            </tr>
          }
        </tbody>
      </table>
    </section>
  `,
})
export class ToolTable {
  readonly byTool = input.required<Summary['by_tool']>();

  protected readonly rows = computed(() => {
    const tools = Object.keys(UNITS) as Tool[];
    const total = tools.reduce((sum, tool) => sum + this.byTool()[tool].cost_usd, 0);
    return tools.map((tool) => ({
      tool,
      unit: UNITS[tool],
      share: total > 0 ? this.byTool()[tool].cost_usd / total : 0,
      ...this.byTool()[tool],
    }));
  });
}

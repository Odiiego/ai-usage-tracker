import { HttpErrorResponse } from '@angular/common/http';
import { Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Subject, catchError, forkJoin, map, of, startWith, switchMap, takeUntil } from 'rxjs';

import { ActivityGraph } from './usage/activity-graph';
import { EventList } from './usage/event-list';
import { SummaryCards } from './usage/summary-cards';
import { ToolTable } from './usage/tool-table';
import { Activity, Summary, UsageEvent } from './usage/usage.models';
import { UsageService } from './usage/usage.service';

interface Ready {
  status: 'ready';
  developerId: string;
  summary: Summary;
  // null quando só o gráfico falhou: o resto da tela continua útil.
  activity: Activity | null;
  events: UsageEvent[];
  nextToken?: string;
  loadingMore?: boolean;
  moreFailed?: boolean;
}

type State = { status: 'idle' | 'loading' | 'empty' | 'error' | 'unavailable' } | Ready;

interface Query {
  developerId: string;
  month: string;
}

@Component({
  selector: 'app-root',
  imports: [SummaryCards, ActivityGraph, ToolTable, EventList],
  templateUrl: './app.html',
})
export class App {
  private readonly usage = inject(UsageService);
  private readonly queries = new Subject<Query>();
  private readonly destroyRef = inject(DestroyRef);

  protected readonly months = [
    'Janeiro',
    'Fevereiro',
    'Março',
    'Abril',
    'Maio',
    'Junho',
    'Julho',
    'Agosto',
    'Setembro',
    'Outubro',
    'Novembro',
    'Dezembro',
  ].map((name, index) => ({ value: String(index + 1).padStart(2, '0'), name }));

  // Developers criados pelo scripts/seed.sh.
  protected readonly examples = [
    { id: 'dev-123', description: 'exemplo do enunciado, com as três ferramentas' },
    { id: 'dev-456', description: 'uso em novembro e dezembro' },
    { id: 'dev-789', description: 'uso de outubro a dezembro' },
    { id: 'dev-demo', description: '75 eventos no ano: mostra o gráfico e o "Carregar mais"' },
  ];

  // Ano e mês atuais em UTC, como a API agrupa.
  private readonly today = new Date().toISOString();
  protected readonly currentYear = this.today.slice(0, 4);
  protected readonly currentMonth = this.today.slice(5, 7);
  protected readonly years = Array.from({ length: 5 }, (_, i) => String(+this.currentYear - i));
  protected readonly state = signal<State>({ status: 'idle' });
  private lastQuery?: Query;

  constructor() {
    this.queries
      .pipe(
        // switchMap cancela a busca anterior quando chega uma nova.
        switchMap((query) => this.load(query)),
        takeUntilDestroyed(),
      )
      .subscribe((state) => this.state.set(state));
  }

  protected search(developerId: string, year: string, month: string): void {
    const id = developerId.trim();
    if (id) {
      this.lastQuery = { developerId: id, month: `${year}-${month}` };
      this.queries.next(this.lastQuery);
    }
  }

  protected retry(): void {
    if (this.lastQuery) {
      this.queries.next(this.lastQuery);
    }
  }

  protected loadMore(): void {
    const current = this.state();
    if (current.status !== 'ready' || !current.nextToken || current.loadingMore) {
      return;
    }
    this.state.set({ ...current, loadingMore: true, moreFailed: false });

    this.usage
      .getEvents(current.developerId, current.nextToken)
      // Uma nova busca cancela a página que ainda está chegando.
      .pipe(takeUntil(this.queries), takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (page) =>
          this.state.set({
            ...current,
            events: [...current.events, ...page.items],
            nextToken: page.next_token,
            loadingMore: false,
            moreFailed: false,
          }),
        // A falha não apaga o que já está na tela.
        error: () => this.state.set({ ...current, loadingMore: false, moreFailed: true }),
      });
  }

  private load({ developerId, month }: Query) {
    return forkJoin({
      summary: this.usage.getSummary(developerId, month),
      list: this.usage.getEvents(developerId),
      activity: this.usage
        .getActivity(developerId, month.slice(0, 4))
        .pipe(catchError(() => of(null))),
    }).pipe(
      map(({ summary, list, activity }): State => ({
        status: 'ready',
        developerId,
        summary,
        activity,
        events: list.items,
        nextToken: list.next_token,
      })),
      // 404 significa que a pessoa não tem eventos. Status 0 (sem rede)
      // ou 5xx significam que o backend está indisponível.
      catchError((error: HttpErrorResponse) => {
        if (error.status === 404) {
          return of<State>({ status: 'empty' });
        }
        const down = error.status === 0 || error.status >= 500;
        return of<State>({ status: down ? 'unavailable' : 'error' });
      }),
      startWith<State>({ status: 'loading' }),
    );
  }
}

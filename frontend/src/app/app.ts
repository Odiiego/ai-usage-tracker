import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Subject, catchError, forkJoin, map, of, startWith, switchMap } from 'rxjs';

import { EventList } from './usage/event-list';
import { SummaryCards } from './usage/summary-cards';
import { ToolTable } from './usage/tool-table';
import { Summary, UsageEvent } from './usage/usage.models';
import { UsageService } from './usage/usage.service';

type State =
  | { status: 'idle' | 'loading' | 'empty' | 'error' }
  | { status: 'ready'; summary: Summary; events: UsageEvent[] };

interface Query {
  developerId: string;
  month: string;
}

@Component({
  selector: 'app-root',
  imports: [SummaryCards, ToolTable, EventList],
  templateUrl: './app.html',
})
export class App {
  private readonly usage = inject(UsageService);
  private readonly queries = new Subject<Query>();

  protected readonly currentMonth = new Date().toISOString().slice(0, 7);
  protected readonly state = signal<State>({ status: 'idle' });

  constructor() {
    this.queries
      .pipe(
        // switchMap cancela a busca anterior quando chega uma nova.
        switchMap((query) => this.load(query)),
        takeUntilDestroyed(),
      )
      .subscribe((state) => this.state.set(state));
  }

  protected search(developerId: string, month: string): void {
    const id = developerId.trim();
    if (id) {
      this.queries.next({ developerId: id, month: month || this.currentMonth });
    }
  }

  private load({ developerId, month }: Query) {
    return forkJoin({
      summary: this.usage.getSummary(developerId, month),
      list: this.usage.getEvents(developerId),
    }).pipe(
      map(({ summary, list }): State => ({ status: 'ready', summary, events: list.items })),
      // 404 significa que a pessoa não tem eventos; o resto é erro.
      catchError((error: HttpErrorResponse) =>
        of<State>({ status: error.status === 404 ? 'empty' : 'error' }),
      ),
      startWith<State>({ status: 'loading' }),
    );
  }
}

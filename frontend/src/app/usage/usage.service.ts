import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { EventList, Summary } from './usage.models';

@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  getSummary(developerId: string, month: string): Observable<Summary> {
    return this.http.get<Summary>(`${this.url(developerId)}/summary`, {
      params: { month },
    });
  }

  getEvents(developerId: string, limit = 20): Observable<EventList> {
    return this.http.get<EventList>(`${this.url(developerId)}/events`, {
      params: { limit },
    });
  }

  private url(developerId: string): string {
    return `/api/developers/${encodeURIComponent(developerId)}`;
  }
}

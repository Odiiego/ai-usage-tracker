import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { Activity, EventList, Summary } from './usage.models';

@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  getSummary(developerId: string, month: string): Observable<Summary> {
    return this.http.get<Summary>(`${this.url(developerId)}/summary`, {
      params: { month },
    });
  }

  getActivity(developerId: string, year: string): Observable<Activity> {
    return this.http.get<Activity>(`${this.url(developerId)}/activity`, {
      params: { year },
    });
  }

  getEvents(developerId: string, nextToken?: string, limit = 20): Observable<EventList> {
    const params: Record<string, string | number> = { limit };
    if (nextToken) {
      params['next_token'] = nextToken;
    }
    return this.http.get<EventList>(`${this.url(developerId)}/events`, { params });
  }

  private url(developerId: string): string {
    return `/api/developers/${encodeURIComponent(developerId)}`;
  }
}

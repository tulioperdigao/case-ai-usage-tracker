import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

import type { EventsResponse } from '../models/event';
import type { Summary } from '../models/summary';

@Injectable({
  providedIn: 'root'
})
export class UsageService {
  private readonly http = inject(HttpClient);

  getSummary(developerId: string, month: string): Observable<Summary> {
    return this.http.get<Summary>(
      `/developers/${encodeURIComponent(developerId)}/summary`,
      { params: { month } }
    );
  }

  getEvents(developerId: string, limit = 20): Observable<EventsResponse> {
    return this.http.get<EventsResponse>(
      `/developers/${encodeURIComponent(developerId)}/events`,
      { params: { limit } }
    );
  }
}

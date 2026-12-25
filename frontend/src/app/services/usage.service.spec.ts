import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting
} from '@angular/common/http/testing';

import { UsageService } from './usage.service';

describe('UsageService', () => {
  let service: UsageService;
  let httpTesting: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting()
      ]
    });

    service = TestBed.inject(UsageService);
    httpTesting = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpTesting.verify();
  });

  it('deve consultar o resumo mensal do desenvolvedor', () => {
    const mockSummary = {
      developer_id: 'dev-123',
      month: '2026-12',
      total_cost_usd: 28.93,
      total_events: 2,
      by_tool: {},
      last_activity: null
    };

    service.getSummary('dev-123', '2026-12').subscribe(
      (summary) => {
        expect(summary).toEqual(mockSummary);
      }
    );

    const request = httpTesting.expectOne(
      '/developers/dev-123/summary?month=2026-12'
    );

    expect(request.request.method).toBe('GET');

    request.flush(mockSummary);
  });

  it('deve consultar os eventos recentes do desenvolvedor', () => {
    service.getEvents('dev-123', 20).subscribe(
      (response) => {
        expect(response.items).toEqual([]);
      }
    );

    const request = httpTesting.expectOne(
      '/developers/dev-123/events?limit=20'
    );

    expect(request.request.method).toBe('GET');

    request.flush({ items: [] });
  });
});

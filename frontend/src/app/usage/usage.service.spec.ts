import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { EventList } from './usage.models';
import { UsageService } from './usage.service';

describe('UsageService', () => {
  let service: UsageService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(UsageService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('pede o resumo do mês escolhido', () => {
    service.getSummary('dev-123', '2026-12').subscribe();

    const request = http.expectOne('/api/developers/dev-123/summary?month=2026-12');
    expect(request.request.method).toBe('GET');
    request.flush({});
  });

  it('entrega os eventos devolvidos pela API', () => {
    const response: EventList = {
      items: [
        {
          event_id: '1',
          tool: 'devin',
          quantity: 2,
          cost_usd: 4.5,
          timestamp: '2026-12-15T10:30:00Z',
        },
      ],
    };
    let received: EventList | undefined;

    service.getEvents('dev-123').subscribe((list) => (received = list));
    http.expectOne('/api/developers/dev-123/events?limit=20').flush(response);

    expect(received).toEqual(response);
  });

  it('envia o token ao pedir a próxima página', () => {
    service.getEvents('dev-123', 'abc').subscribe();

    http.expectOne('/api/developers/dev-123/events?limit=20&next_token=abc').flush({ items: [] });
  });

  it('codifica caracteres especiais do developer', () => {
    service.getEvents('a/b?c').subscribe();

    http.expectOne('/api/developers/a%2Fb%3Fc/events?limit=20').flush({ items: [] });
  });
});

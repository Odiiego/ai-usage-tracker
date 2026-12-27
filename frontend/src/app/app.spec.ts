import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { App } from './app';

describe('App', () => {
  let fixture: ComponentFixture<App>;
  let page: HTMLElement;
  let http: HttpTestingController;

  beforeEach(async () => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    fixture = TestBed.createComponent(App);
    page = fixture.nativeElement;
    http = TestBed.inject(HttpTestingController);
    await fixture.whenStable();
  });

  function search(developerId: string) {
    page.querySelector<HTMLInputElement>('input[name=developer]')!.value = developerId;
    page.querySelector<HTMLInputElement>('input[name=month]')!.value = '2026-12';
    page.querySelector('button')!.click();
  }

  const summaryUrl = '/api/developers/dev-123/summary?month=2026-12';
  const eventsUrl = '/api/developers/dev-123/events?limit=20';

  it('mostra o carregamento e depois o resumo', async () => {
    search('dev-123');
    await fixture.whenStable();
    expect(page.textContent).toContain('Carregando');

    const none = { quantity: 0, cost_usd: 0, events: 0 };
    http.expectOne(summaryUrl).flush({
      total_cost_usd: 28.73,
      total_events: 2,
      last_activity: null,
      by_tool: { devin: none, copilot: none, bedrock: none },
    });
    http.expectOne(eventsUrl).flush({ items: [] });
    await fixture.whenStable();

    expect(page.textContent).toContain('$28.73');
  });

  it('mostra o estado vazio quando a API responde 404', async () => {
    search('dev-123');
    http.expectOne(summaryUrl).flush({}, { status: 404, statusText: 'Not Found' });
    await fixture.whenStable();

    expect(page.textContent).toContain('Nenhum evento encontrado');
  });

  it('mostra erro quando a API falha', async () => {
    search('dev-123');
    http.expectOne(summaryUrl).flush({}, { status: 500, statusText: 'Erro' });
    await fixture.whenStable();

    expect(page.textContent).toContain('Não foi possível carregar');
  });
});

import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { App } from './app';
import { appConfig } from './app.config';

describe('App', () => {
  let fixture: ComponentFixture<App>;
  let page: HTMLElement;
  let http: HttpTestingController;

  beforeEach(async () => {
    TestBed.configureTestingModule({
      // Usa a configuração real, para testar também o formato dos números.
      providers: [...appConfig.providers, provideHttpClient(), provideHttpClientTesting()],
    });
    fixture = TestBed.createComponent(App);
    page = fixture.nativeElement;
    http = TestBed.inject(HttpTestingController);
    await fixture.whenStable();
  });

  function search(developerId: string) {
    page.querySelector<HTMLInputElement>('input[name=developer]')!.value = developerId;
    page.querySelector<HTMLSelectElement>('select[name=month]')!.value = '12';
    page.querySelector<HTMLSelectElement>('select[name=year]')!.value = '2026';
    page.querySelector<HTMLButtonElement>('button[type=submit]')!.click();
  }

  const summaryUrl = '/api/developers/dev-123/summary?month=2026-12';
  const eventsUrl = '/api/developers/dev-123/events?limit=20';
  const activityUrl = '/api/developers/dev-123/activity?year=2026';
  const activity = { developer_id: 'dev-123', year: '2026', days: [] };

  it('falha só no gráfico não esconde o resumo nem a lista', async () => {
    const none = { quantity: 0, cost_usd: 0, events: 0 };
    search('dev-123');
    http.expectOne(activityUrl).flush({}, { status: 500, statusText: 'Erro' });
    http.expectOne(summaryUrl).flush({
      total_cost_usd: 28.73,
      total_events: 2,
      last_activity: null,
      by_tool: { devin: none, copilot: none, bedrock: none },
    });
    http.expectOne(eventsUrl).flush({ items: [] });
    await fixture.whenStable();

    expect(page.querySelector('app-summary-cards')).not.toBeNull();
    expect(page.querySelector('app-event-list')).not.toBeNull();
    expect(page.querySelector('app-activity-graph')).toBeNull();
    expect(page.textContent).toContain('Não foi possível carregar o gráfico');
  });

  it('mostra os números no formato brasileiro', async () => {
    const none = { quantity: 0, cost_usd: 0, events: 0 };
    search('dev-123');
    http.expectOne(summaryUrl).flush({
      total_cost_usd: 1234.5,
      total_events: 1,
      last_activity: null,
      by_tool: {
        devin: none,
        copilot: none,
        bedrock: { quantity: 132000, cost_usd: 1234.5, events: 1 },
      },
    });
    http.expectOne(eventsUrl).flush({ items: [] });
    http
      .expectOne(activityUrl)
      .flush({ ...activity, days: [{ date: '2026-12-15', events: 1, cost_usd: 1234.5 }] });
    await fixture.whenStable();

    // O espaço entre "US$" e o valor é um espaço que não quebra linha.
    expect(page.querySelector('app-summary-cards')!.textContent).toContain('US$\u00a01.234,50');
    expect(page.querySelector('app-tool-table')!.textContent).toContain('132.000 tokens');
    expect(page.querySelector('.day[title^="15/12/2026"]')!.getAttribute('title')).toContain(
      'US$\u00a01.234,50',
    );
  });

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
    http.expectOne(activityUrl).flush(activity);
    await fixture.whenStable();

    expect(page.textContent).toContain('US$\u00a028,73');
  });

  it('acrescenta a próxima página ao clicar em carregar mais', async () => {
    const event = (id: string) => ({
      event_id: id,
      tool: 'devin',
      quantity: 1,
      cost_usd: 1,
      timestamp: '2026-12-15T10:30:00Z',
    });
    const none = { quantity: 0, cost_usd: 0, events: 0 };

    search('dev-123');
    http.expectOne(summaryUrl).flush({
      total_cost_usd: 2,
      total_events: 2,
      last_activity: null,
      by_tool: { devin: none, copilot: none, bedrock: none },
    });
    http.expectOne(eventsUrl).flush({ items: [event('1')], next_token: 'abc' });
    http.expectOne(activityUrl).flush(activity);
    await fixture.whenStable();

    page.querySelector<HTMLButtonElement>('button.more')!.click();
    http.expectOne(`${eventsUrl}&next_token=abc`).flush({ items: [event('2')] });
    await fixture.whenStable();

    expect(page.querySelectorAll('app-event-list tbody tr').length).toBe(2);
    expect(page.querySelector('button.more')).toBeNull();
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

    expect(page.textContent).toContain('o servidor está indisponível');
    expect(page.textContent).toContain('Tentar novamente');
  });

  it('consulta dezembro de 2026 ao escolher um exemplo', () => {
    const buttons = [...page.querySelectorAll<HTMLButtonElement>('.examples button')];
    buttons.find((button) => button.textContent!.trim() === 'dev-123')!.click();

    expect(page.querySelector<HTMLInputElement>('input[name=developer]')!.value).toBe('dev-123');
    http.expectOne(summaryUrl);
    http.expectOne(eventsUrl);
    http.expectOne(activityUrl);
  });
});

import { randomUUID } from 'node:crypto';

import { Page, expect, test } from '@playwright/test';

async function search(page: Page, developerId: string, month: string) {
  await page.goto('/');
  await page.getByLabel('Developer ID').fill(developerId);
  const [year, monthNumber] = month.split('-');
  await page.getByLabel('Ano').selectOption(year);
  await page.getByLabel('Mês').selectOption(monthNumber);
  await page.getByRole('button', { name: 'Consultar' }).click();
}

test('evento enviado pela API aparece na tela', async ({ page, request }) => {
  // Um developer novo a cada execução deixa o teste independente do seed.
  const developerId = `e2e-${randomUUID()}`;
  const timestamp = new Date(Date.now() - 60_000).toISOString();

  const created = await request.post('/api/events', {
    data: {
      event_id: randomUUID(),
      developer_id: developerId,
      tool: 'devin',
      quantity: 12.5,
      cost_usd: 28.13,
      timestamp,
    },
  });
  expect(created.status()).toBe(201);

  await search(page, developerId, timestamp.slice(0, 7));

  await expect(page.locator('app-summary-cards')).toContainText('US$ 28,13');
  await expect(page.locator('app-tool-table')).toContainText('12,5 ACUs');
  await expect(page.locator('app-event-list tbody tr')).toHaveCount(1);
  // Um único dia do gráfico fica pintado.
  await expect(page.locator('app-activity-graph .heatmap .day[data-level="4"]')).toHaveCount(1);
});

test('evento inválido é recusado com todos os erros', async ({ request }) => {
  const response = await request.post('/api/events', { data: {} });

  expect(response.status()).toBe(400);
  const body = await response.json();
  expect(body.errors).toHaveLength(6);
});

test('developer sem eventos mostra o estado vazio', async ({ page }) => {
  await search(page, `e2e-${randomUUID()}`, '2026-12');

  await expect(page.getByText('Nenhum evento encontrado')).toBeVisible();
});

test('falha da API mostra o estado de erro', async ({ page }) => {
  // Simula a falha sem precisar derrubar a API.
  await page.route('**/api/developers/**', (route) => route.fulfill({ status: 500 }));

  await search(page, 'dev-123', '2026-12');

  await expect(page.getByRole('alert')).toContainText('Não foi possível carregar');
  await expect(page.getByRole('button', { name: 'Tentar novamente' })).toBeVisible();
});

test('falha só no gráfico mantém o resumo e a lista na tela', async ({ page, request }) => {
  const developerId = `e2e-${randomUUID()}`;
  const created = await request.post('/api/events', {
    data: {
      event_id: randomUUID(),
      developer_id: developerId,
      tool: 'bedrock',
      quantity: 132000,
      cost_usd: 1.98,
      timestamp: '2026-12-01T10:00:00Z',
    },
  });
  expect(created.status()).toBe(201);
  await page.route('**/activity?**', (route) => route.fulfill({ status: 500 }));

  await search(page, developerId, '2026-12');

  await expect(page.getByRole('alert')).toContainText('Não foi possível carregar o gráfico');
  await expect(page.locator('app-tool-table')).toContainText('132.000 tokens');
  await expect(page.locator('app-event-list tbody tr')).toHaveCount(1);
});

test('o mesmo event_id não é registrado duas vezes', async ({ request }) => {
  const event = {
    event_id: randomUUID(),
    developer_id: `e2e-${randomUUID()}`,
    tool: 'copilot',
    quantity: 10,
    cost_usd: 0.4,
    timestamp: '2026-12-01T10:00:00Z',
  };

  const first = await request.post('/api/events', { data: event });
  const second = await request.post('/api/events', {
    data: { ...event, timestamp: '2026-12-02T10:00:00Z' },
  });

  expect(first.status()).toBe(201);
  expect(second.status()).toBe(409);
});

test('carregar mais traz o restante dos eventos', async ({ page, request }) => {
  const developerId = `e2e-${randomUUID()}`;
  // 21 eventos: um a mais que o tamanho da página.
  for (let i = 0; i < 21; i++) {
    const created = await request.post('/api/events', {
      data: {
        event_id: randomUUID(),
        developer_id: developerId,
        tool: 'copilot',
        quantity: 1,
        cost_usd: 0.04,
        timestamp: new Date(Date.UTC(2026, 11, 1, 10, i)).toISOString(),
      },
    });
    expect(created.status()).toBe(201);
  }
  const rows = page.locator('app-event-list tbody tr');
  const more = page.getByRole('button', { name: 'Carregar mais' });

  await search(page, developerId, '2026-12');
  await expect(rows).toHaveCount(20);
  await more.click();

  await expect(rows).toHaveCount(21);
  await expect(more).toBeHidden();
});

test('valor extremo responde 400, não 500', async ({ request }) => {
  const response = await request.post('/api/events', {
    data: {
      event_id: randomUUID(),
      developer_id: 'a'.repeat(3000),
      tool: 'devin',
      quantity: 1e200,
      cost_usd: 1,
      timestamp: '2026-12-01T10:00:00Z',
    },
  });

  expect(response.status()).toBe(400);
  const body = await response.json();
  expect(body.errors.map((e: { field: string }) => e.field)).toEqual(['developer_id', 'quantity']);
});

test('botão de exemplo continua legível com o mouse em cima', async ({ page }) => {
  await page.goto('/');
  const button = page.getByRole('button', { name: 'dev-123' });

  await button.hover();

  const { color, background } = await button.evaluate((element) => {
    const style = getComputedStyle(element);
    return { color: style.color, background: style.backgroundColor };
  });
  expect(color).not.toBe(background);
});

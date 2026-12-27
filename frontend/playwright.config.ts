import { defineConfig } from '@playwright/test';

// Os testes usam o ambiente completo: rode `make up` antes.
export default defineConfig({
  testDir: './e2e',
  forbidOnly: !!process.env['CI'],
  reporter: 'list',
  use: {
    baseURL: 'http://localhost:4200',
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
});

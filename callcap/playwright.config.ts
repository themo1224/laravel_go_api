import { defineConfig } from '@playwright/test';

export default defineConfig({
    testDir: './e2e',
    timeout: 60_000,
    fullyParallel: false,
    use: {
        baseURL: 'http://127.0.0.1:4173',
        trace: 'on-first-retry',
    },
    webServer: [
        {
            command: 'go run .',
            url: 'http://127.0.0.1:8000/up',
            reuseExistingServer: !process.env.CI,
            timeout: 120_000,
        },
        {
            command: 'npx pnpm@12.23.0 preview',
            cwd: '../admin',
            url: 'http://127.0.0.1:4173',
            reuseExistingServer: !process.env.CI,
            timeout: 120_000,
        },
    ],
});

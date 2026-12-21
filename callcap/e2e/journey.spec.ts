import { expect, test } from '@playwright/test';
import { readFileSync } from 'node:fs';

const tokens = JSON.parse(readFileSync(new URL('./.tokens.json', import.meta.url), 'utf8')) as {
    admin: string;
    reader: string;
    south: string;
};

test('admin cap change, denied call, ledger lookup, and reader restrictions', async ({ page, request }) => {
    await page.goto('/sign-in');
    await page.getByRole('button', { name: 'Admin demo' }).click();
    await expect(page.getByRole('heading', { name: 'Balances and limits' })).toBeVisible();

    await page.getByLabel('Limit for south (cents)').first().fill('0');
    await page.getByRole('row', { name: /south/ }).getByRole('button', { name: 'Save' }).click();
    await expect(page.getByText('Limit updated.')).toBeVisible();

    const denied = await request.post('http://127.0.0.1:8000/api/v1/executions', {
        headers: {
            Authorization: `Bearer ${tokens.south}`,
            'Idempotency-Key': 'playwright-deny',
            'Content-Type': 'application/json',
        },
        data: { tool: 'enrich_contact', input: { contact_id: 'demo_42' } },
    });
    expect(denied.status()).toBe(409);
    const body = (await denied.json()) as { id: string; reason: string };
    expect(body.reason).toBe('budget_exceeded');

    await page.getByRole('link', { name: 'Executions' }).click();
    await page.getByLabel('Execution ID').fill(body.id);
    await page.getByRole('button', { name: 'Filter ledger' }).click();
    await page.getByRole('link', { name: body.id }).click();
    await expect(page.getByText('south', { exact: true })).toBeVisible();
    await expect(page.getByText('budget_exceeded (denied)')).toBeVisible();
    await expect(page.getByText('$0.25')).toBeVisible();
    await expect(page.getByRole('cell', { name: 'budget_exceeded' })).toBeVisible();

    await page.getByRole('button', { name: 'Account menu' }).click();
    await page.getByRole('menuitem', { name: 'Sign out' }).click();
    await page.getByRole('button', { name: 'Sign out' }).click();
    await page.getByRole('button', { name: 'Reader demo' }).click();
    await expect(page.getByText('Readers can inspect balances. Only an admin can change a limit.')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Save' })).toHaveCount(0);

    await page.getByRole('link', { name: 'Grants' }).click();
    await expect(page.getByText('Readers can inspect grants. Only an admin can change them.')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Revoke grant' })).toHaveCount(0);
});

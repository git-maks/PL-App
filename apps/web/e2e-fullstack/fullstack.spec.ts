import { expect, test, type Page } from '@playwright/test';
import { onboard } from '../e2e/demo';

// Requires: `uniquest seed -admin admin@pollub.test` and the server running with
// UQ_DEV_LOGIN_CODES=true (login codes are shown in the UI instead of e-mailed).

async function loginAsAdmin(page: Page) {
	await onboard(page, 'Organizator testowy');
	await page.goto('/settings');
	await page.getByRole('button', { name: 'Dodaj e-mail' }).click();
	await page.getByRole('textbox', { name: 'Adres e-mail' }).fill('admin@pollub.test');
	await page.getByRole('checkbox', { name: /16 lat/ }).check();
	await page.getByRole('button', { name: 'Wyślij kod' }).click();
	const code = (await page.locator('.dev strong').textContent())!.trim();
	await page.getByRole('textbox', { name: 'Kod' }).fill(code);
	await page.getByRole('button', { name: 'Potwierdź' }).click();
	await expect(page.getByText('admin@pollub.test', { exact: true })).toBeVisible();
}

test('staff display → manual code → rating → XP, against the Go backend', async ({ browser }) => {
	// Staff and player are separate accounts, so the test does not depend on earlier runs' scans.
	const staff = await (await browser.newContext()).newPage();
	await loginAsAdmin(staff);
	await staff.goto('/staff');
	await staff.getByRole('link', { name: 'Wyświetl kod QR' }).first().click();
	const code = (await staff.locator('.code').first().textContent())!.trim();
	expect(code).toMatch(/^[A-Z2-9]{6}$/);

	const page = await (await browser.newContext()).newPage();
	await onboard(page, 'Gracz z kodu');
	await page.goto('/scan');
	// The manual option is also offered directly if the browser has no usable camera.
	await page.getByRole('button', { name: 'Wpisz kod ręcznie', exact: true }).click();
	await page.getByRole('textbox', { name: 'Kod stacji' }).fill(code);
	await page.getByRole('button', { name: 'Zatwierdź', exact: true }).click();
	await page.waitForURL(/\/scan\/rate\?id=/);
	await page.getByRole('button', { name: 'Zatwierdź ocenę' }).click();
	await expect(page.getByText(/^\+\d+ XP$/)).toBeVisible();
	await page.getByRole('link', { name: 'Panel bohatera' }).click();
	await expect(page.getByText('0/5 ocenionych aktywności')).toHaveCount(0);
	await expect(page.getByText('1/5 ocenionych aktywności')).toBeVisible();
});

test('team invite: a second player joins and the captain sees it live (SSE)', async ({ browser }) => {
	const captain = await (await browser.newContext()).newPage();
	await onboard(captain, 'Kapitan Nemo');
	await captain.goto('/team');
	await captain.getByLabel('Nazwa drużyny').fill('Nautilus');
	await captain.getByRole('button', { name: 'Utwórz drużynę' }).click();
	await expect(captain.getByText('1/5 członków', { exact: false })).toBeVisible();
	await captain.getByRole('button', { name: 'Zaproś' }).click();
	const code = (await captain.locator('.invite .code').textContent())!.trim();
	await captain.keyboard.press('Escape');

	const sailor = await (await browser.newContext()).newPage();
	await onboard(sailor, 'Marynarz');
	await sailor.goto('/t/' + code);
	await sailor.getByRole('button', { name: 'Dołącz do drużyny' }).click();
	await sailor.waitForURL('**/team');
	await expect(sailor.getByRole('heading', { name: 'Nautilus' })).toBeVisible();

	// No reload: the captain's page updates from the event stream.
	await expect(captain.getByText('2/5 członków', { exact: false })).toBeVisible();
	await expect(captain.getByText('Marynarz', { exact: true })).toBeVisible();
});

test('printable poster: the static station code is accepted by the server', async ({ browser }) => {
	const staff = await (await browser.newContext()).newPage();
	await loginAsAdmin(staff);
	await staff.goto('/staff');
	await staff.getByRole('link', { name: 'Plakat do druku' }).nth(1).click();
	await expect(staff.getByRole('img', { name: /^Kod QR stacji/ })).toBeVisible();
	const id = new URL(staff.url()).searchParams.get('id')!;
	const res = await staff.request.get(`/api/v1/staff/stations/${id}/poster`, { headers: { 'X-Requested-With': 'uniquest' } });
	expect(res.ok()).toBe(true);
	const { payload } = (await res.json()) as { payload: string };
	expect(payload).toMatch(/\/q\/s\.[0-9a-f]{32}\.[\w-]{12}$/);

	const player = await (await browser.newContext()).newPage();
	await onboard(player, 'Gracz z plakatu');
	await player.goto(new URL(payload).pathname);
	await player.waitForURL(/\/scan\/rate\?id=/);
	await expect(player.getByRole('button', { name: 'Zatwierdź ocenę' })).toBeVisible();
});

test('administrator prepares a station and downloads a QR poster from a draft edition', async ({ page }) => {
	await loginAsAdmin(page);
	await page.goto('/admin');
	await page.getByRole('link', { name: 'Zarządzaj edycjami i stacjami' }).click();
	await page.getByRole('button', { name: 'Nowa edycja' }).click();
	await page.getByLabel('Nazwa edycji').fill('Edycja testowa');
	await page.getByLabel('Początek edycji').fill('2027-05-01T09:00');
	await page.getByLabel('Koniec edycji').fill('2027-05-01T16:00');
	await page.getByRole('button', { name: 'Zapisz szkic' }).click();
	await expect(page.getByRole('combobox', { name: 'Edycja', exact: true }).locator('option:checked')).toHaveText('Edycja testowa · Szkic');

	await page.getByRole('button', { name: 'Dodaj stację' }).click();
	await page.getByLabel('Nazwa stacji').fill('Pracownia prototypów');
	await page.getByRole('combobox', { name: 'Miejsce na mapie', exact: true }).selectOption({ label: 'Wydział Mechaniczny' });
	await page.getByLabel('Koniec zajęć').fill('2027-05-01T10:00');
	await page.getByRole('button', { name: 'Zapisz stację' }).click();
	await expect(page.getByRole('heading', { name: 'Pracownia prototypów' })).toBeVisible();

	await page.getByRole('button', { name: 'Przypisz moderatorów' }).click();
	await page.getByLabel('E-maile moderatorów').fill('admin@pollub.test');
	await page.getByRole('button', { name: 'Zapisz moderatorów' }).click();
	await expect(page.getByText('Moderatorzy: admin@pollub.test')).toBeVisible();

	await page.getByRole('link', { name: 'Plakat QR' }).click();
	await expect(page.getByRole('heading', { name: 'Pracownia prototypów' })).toBeVisible();
	await expect(page.getByText('Edycja testowa', { exact: true })).toBeVisible();
	const [download] = await Promise.all([
		page.waitForEvent('download'),
		page.getByRole('button', { name: 'Pobierz QR (SVG)' }).click()
	]);
	expect(download.suggestedFilename()).toMatch(/\.svg$/);
	expect(await download.failure()).toBeNull();

	await page.getByRole('link', { name: 'Zamknij' }).click();
	await expect(page.getByRole('combobox', { name: 'Edycja', exact: true }).locator('option:checked')).toHaveText('Edycja testowa · Szkic');
});

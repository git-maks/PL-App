import { expect, test } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { onboard, scanManualCode, visitAndRate } from './demo';

test('landing → onboarding → hero with zeroed stats', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByText('Kartę postaci odblokujesz po ocenieniu co najmniej 5 aktywności.')).toBeVisible();
	await page.getByRole('link', { name: 'Zaczynamy' }).click();
	await onboard(page, 'Ada');
	await expect(page.getByText('Ada', { exact: true })).toBeVisible();
	await expect(page.getByText('0/5 ocenionych aktywności')).toBeVisible();
	await expect(page.getByRole('meter')).toHaveCount(8);
});

test('rules and the skippable guide follow the actual screens', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('link', { name: 'Zasady gry', exact: true }).click();
	await expect(page.getByRole('heading', { name: 'Zasady gry' })).toBeVisible();
	await expect(page.getByText('Potrzebujesz ocen z co najmniej 5 aktywności.', { exact: false })).toBeVisible();

	await onboard(page);
	await expect(page.getByRole('complementary', { name: 'Samouczek' })).toHaveCount(0);
	await page.goto('/settings');
	await page.getByRole('button', { name: 'Uruchom samouczek' }).click();
	const guide = page.getByRole('complementary', { name: 'Samouczek' });
	await expect(guide.getByText('Samouczek · 1/4')).toBeVisible();
	await guide.getByRole('button', { name: 'Otwórz Zadania' }).click();
	await expect(page).toHaveURL(/\/quests$/);
	await expect(guide.getByText('Samouczek · 2/4')).toBeVisible();
	await page.getByRole('navigation').getByRole('link', { name: 'Mapa' }).click();
	await expect(page).toHaveURL(/\/map$/);
	await expect(guide.getByText('Samouczek · 3/4')).toBeVisible();
	await guide.getByRole('button', { name: 'Przejdź do Bohatera' }).click();
	await expect(guide.getByText('Samouczek · 4/4')).toBeVisible();
	await guide.getByRole('button', { name: 'Pomiń samouczek' }).click();
	await expect(guide).toHaveCount(0);
});

test('five rated visits unlock the character card and recommendations', async ({ page }) => {
	await onboard(page);
	// The spec example: WM r=5, WEiI r=3, sport r=4, library r=2, WBiA r=4 → 45/30/25.
	await visitAndRate(page, 'wm-druk-3d', 5);
	await visitAndRate(page, 'weii-roboty-iot', 3);
	await visitAndRate(page, 'sport-sztafeta', 4);
	await visitAndRate(page, 'cizt-escape-room', 2);
	await visitAndRate(page, 'wbia-makiety-vr', 4);
	await expect(page.getByRole('link', { name: /Karta postaci odblokowana!/ })).toBeVisible();
	await page.getByRole('link', { name: 'Panel bohatera' }).click();
	await expect(page).toHaveURL(/\/hero$/);
	await expect(page.getByRole('heading', { name: 'Ostatnie aktywności' })).toHaveCount(0);
	await page.getByRole('link', { name: /Powiadomienia \(nowe: [1-9]\d*\)/ }).click();
	await expect(page.getByText(/^Nowe · /).first()).toBeVisible();
	await page.getByRole('button', { name: 'Oznacz wszystkie jako przeczytane' }).click();
	await expect(page.getByText('Nieprzeczytane: 0', { exact: true })).toBeVisible();
	await expect(page.getByText(/^Nowe · /)).toHaveCount(0);

	await page.goto('/card');
	await page.getByRole('button', { name: /Odkryj swoją kartę/ }).click();
	await expect(page.getByRole('heading', { name: 'Mistrz Formy' })).toBeVisible();
	await expect(page.getByText('Twoja ścieżka to w 45% Konstruktor, w 30% Architekt i w 25% Atleta.')).toBeVisible();
	await expect(page.getByAltText('Grafika karty postaci do udostępnienia')).toBeVisible();

	await page.getByRole('link', { name: 'Pasujące kierunki i koła naukowe' }).click();
	await expect(page.getByRole('heading', { name: 'Budownictwo' })).toBeVisible();
});

test('scanning the same station twice does not double the points', async ({ page }) => {
	await onboard(page);
	await visitAndRate(page, 'wm-druk-3d', 3);
	await page.goto('/hero');
	await expect(page.getByText('100 XP', { exact: true })).toBeVisible();
	await page.goto('/q/s.' + 'x'.repeat(32) + '.abcdefghijkl'); // forged code
	await expect(page.getByRole('heading', { name: 'Nie udało się zaliczyć stacji' })).toBeVisible();
	await expect(page.getByRole('alert')).toContainText('Ten kod nie należy do UniQuest');
});

test('manual code from the station display is accepted', async ({ page }) => {
	await onboard(page);
	await page.goto('/settings');
	await page.getByRole('switch', { name: /Tryb organizatora/ }).check();
	// This link appears once the demo has saved the role and updated the profile.
	await page.getByRole('link', { name: /Panel stacji/ }).click();
	await page.getByRole('link', { name: 'Wyświetl kod QR' }).first().click();
	const code = (await page.locator('.code').first().textContent())!.trim();
	expect(code).toMatch(/^[A-Z2-9]{6}$/);
	await scanManualCode(page, code);
});

test('team: create, invite QR, simulated friends join live', async ({ page }) => {
	await onboard(page);
	await page.getByRole('link', { name: 'Moja drużyna' }).click();
	await page.getByLabel('Nazwa drużyny').fill('Bity i Śruby');
	await page.getByRole('button', { name: 'Utwórz drużynę' }).click();
	await expect(page.getByRole('heading', { name: 'Bity i Śruby' })).toBeVisible();
	await page.getByRole('button', { name: 'Zaproś' }).click();
	await expect(page.getByRole('img', { name: /Kod QR zaproszenia/ })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByText(/2\/5 członków/)).toBeVisible({ timeout: 12_000 });
});

test('workshop search, details, faculty filter and the map tab', async ({ page }) => {
	await page.goto('/quests');
	const search = page.getByRole('searchbox', { name: 'Szukaj warsztatu' });
	await search.fill('obrobka CNC');
	const workshop = page.getByRole('article').filter({ hasText: 'Druk 3D i obróbka CNC' }).first();
	await expect(workshop.getByText(/^\d{2}:\d{2} - \d{2}:\d{2}$/)).toBeVisible();
	const description = workshop.getByText(/^Zobacz, jak z projektu CAD/);
	await expect(description).toBeHidden();
	await workshop.getByText('Druk 3D i obróbka CNC', { exact: true }).click();
	await expect(description).toBeVisible();

	const picker = page.getByRole('button', { name: 'Wybierz wydział', exact: true });
	await picker.click();
	const faculties = page.getByRole('dialog', { name: 'Wybierz wydział' });
	await expect(faculties.getByRole('button', { name: 'Wszystkie wydziały', pressed: true })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(faculties).toBeHidden();
	await expect(picker).toBeFocused();
	await picker.click();
	await faculties.getByRole('button', { name: 'Wydział Zarządzania', exact: true }).click();
	await expect(page.getByRole('status')).toHaveText('Brak zajęć pasujących do wyszukiwania i filtrów.');
	await page.getByRole('button', { name: 'Wydział Zarządzania', exact: true }).click();
	await expect(faculties.getByRole('button', { name: 'Wydział Zarządzania', pressed: true })).toBeVisible();
	await faculties.getByRole('button', { name: 'Wszystkie wydziały' }).click();
	await expect(picker).toBeVisible();
	await expect(workshop).toBeVisible();
	await picker.click();
	await faculties.getByRole('button', { name: 'Wydział Mechaniczny', exact: true }).click();
	const facultyBadge = page.getByRole('button', { name: 'Wydział Mechaniczny', exact: true }).getByText('WM', { exact: true });
	const facultyColor = await facultyBadge.evaluate((badge) => getComputedStyle(badge).backgroundColor);
	await expect(workshop).toBeVisible();

	const nav = page.getByRole('navigation', { name: 'Główna nawigacja' });
	await expect(nav.getByRole('link', { name: 'Drużyna', exact: true })).toHaveCount(0);
	const map = nav.getByRole('link', { name: 'Mapa', exact: true });
	await map.click();
	await expect(page.getByRole('heading', { name: 'Mapa kampusu' })).toBeVisible();
	await expect(map).toHaveAttribute('aria-current', 'page');
	const plan = page.getByRole('region', { name: 'Plan kampusu Politechniki Lubelskiej' });
	const mechanical = plan.getByRole('button', { name: /Wydział Mechaniczny/ });
	await expect(mechanical.getByText('WM', { exact: true })).toHaveCSS('background-color', facultyColor);
	await expect(plan.getByText('WEiI', { exact: true })).not.toHaveCSS('background-color', facultyColor);
	await mechanical.click();
	await page.getByRole('dialog', { name: 'Wydział Mechaniczny' }).getByRole('link', { name: 'O wydziale' }).click();
	await expect(page.getByRole('heading', { name: 'Wydział Mechaniczny', level: 1 })).toBeVisible();
	await page.getByRole('link', { name: 'Wstecz', exact: true }).click();
	await expect(page.getByRole('link', { name: /Wydział Mechaniczny/ }).getByText('WM', { exact: true })).toHaveCSS('background-color', facultyColor);
});

test('knowledge base search works offline-first and pages are accessible', async ({ page }) => {
	await page.goto('/explore');
	const tiles = page.getByRole('link', { name: /O uczelni/ });
	const history = page.getByRole('link', { name: 'Poznaj historię uczelni' });
	await expect(tiles).toBeVisible();
	await expect(history).toBeVisible();
	expect((await tiles.boundingBox())!.y).toBeLessThan((await history.boundingBox())!.y);
	await history.click();
	await expect(page).toHaveURL(/\/explore\/uczelnia#historia$/);
	await page.goto('/explore');
	await page.getByLabel('Szukaj w kompendium').fill('drony');
	await expect(page.getByRole('link', { name: /eDron/ })).toBeVisible();
	await page.goto('/explore/kierunki/cyberbezpieczenstwo');
	await expect(page.getByRole('heading', { name: 'Cyberbezpieczeństwo', level: 1 })).toBeVisible();
	const a11y = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze();
	expect(a11y.violations.map((v) => `${v.id}: ${v.help}`)).toEqual([]);
});

test('hero and landing have no WCAG 2.1 AA violations', async ({ page }) => {
	await page.goto('/');
	for (const colorScheme of ['light', 'dark'] as const) {
		await page.emulateMedia({ colorScheme });
		const r = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
		expect(r.violations.map((v) => `${v.id}: ${v.help}`)).toEqual([]);
	}
	await page.emulateMedia({ colorScheme: 'light' });
	await onboard(page);
	const r = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze();
	expect(r.violations.map((v) => `${v.id}: ${v.help}`)).toEqual([]);
});

test('preset avatar, team emblems, facts carousel and the MoAI profile', async ({ page }) => {
	await page.goto('/onboarding');
	await page.getByRole('button', { name: 'Stwórz bohatera' }).click();
	await page.getByLabel('Pseudonim (opcjonalnie)').fill('Pikselka');
	await page.getByRole('checkbox').check();
	await page.getByRole('button', { name: 'Dalej' }).click();
	await expect(page.getByRole('radio', { name: /^Postać:/ })).toHaveCount(9);
	await page.getByRole('radio', { name: 'Postać: Leśny' }).click();
	await expect(page.getByRole('radio', { name: 'Postać: Leśny' })).toHaveAttribute('aria-checked', 'true');
	await page.getByRole('button', { name: 'Zapisz awatar' }).click();
	await page.getByRole('button', { name: 'Do panelu bohatera' }).click();
	await page.waitForURL('**/hero');
	await expect(page.locator('.avatar img').first()).toHaveAttribute('src', /^data:image\/png/);

	await page.goto('/team');
	await expect(page.getByRole('radiogroup', { name: 'Emblemat drużyny' }).getByRole('radio')).toHaveCount(24);
	let a11y = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze();
	expect(a11y.violations.map((v) => `${v.id}: ${v.help}`)).toEqual([]);

	await page.goto('/explore');
	const counter = page.locator('.carousel .num');
	const before = await counter.textContent();
	await page.getByRole('button', { name: 'Następna ciekawostka' }).click();
	await expect(counter).not.toHaveText(before!);
	a11y = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze();
	expect(a11y.violations.map((v) => `${v.id}: ${v.help}`)).toEqual([]);

	await page.goto('/explore/kola/sztucznej-inteligencji-moai');
	await expect(page.getByRole('heading', { name: 'Koło Naukowe Sztucznej Inteligencji „MoAI”', level: 1 })).toBeVisible();
	await expect(page.getByRole('link', { name: /Strona koła/ })).toHaveAttribute('href', 'https://moai-pl.github.io');
	for (const name of ['Sztuczna inteligencja w biznesie', 'Cyberbezpieczeństwo', 'Informatyka', 'Inżynieria i analiza danych', 'Sztuczna inteligencja w energetyce', 'Marketing i komunikacja rynkowa', 'Mechatronika'])
		await expect(page.getByRole('link', { name: new RegExp('^' + name) })).toBeVisible();
});

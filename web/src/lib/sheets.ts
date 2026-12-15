// The sheets and dialogs open over the page: the hub's (aria-modal) and the games' overlays
// (role="dialog", some without aria-modal). The app's back button and edge swipe close them
// before anything else, and nothing of the app's own pops up over one.
// mobile/android/app/src/main/res/raw/predictive_back.js tells them apart the same way.
const SHEETS = '[aria-modal="true"], dialog[open], [role="dialog"], [role="alertdialog"]';

/** The open sheets on screen, in page order (the last is usually on top). */
export function openSheets(): HTMLElement[] {
	return [...document.querySelectorAll<HTMLElement>(SHEETS)].filter((el) => el.getClientRects().length > 0);
}

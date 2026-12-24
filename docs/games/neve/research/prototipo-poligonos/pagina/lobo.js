// The enemy of this page's fight: the copper wolf of criaturas.js, under the name the page has always called it.
import { criatura } from './criaturas.js';
export const lobo = async () => {
	const b = await criatura('lobo_de_cobre');
	return { ...b, quem: 'lobo' };
};

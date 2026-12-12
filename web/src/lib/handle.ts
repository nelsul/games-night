// @handles: the rule the account service checks, and the ones suggested from a name.

export const handleRe = /^[a-z0-9._]{3,20}$/;

// Letters that don't come apart into a plain letter and an accent.
const spelled: Record<string, string> = { ß: 'ss', ø: 'o', ł: 'l', æ: 'ae', œ: 'oe', đ: 'd', ð: 'd', þ: 'th', ı: 'i' };

/** The words of a name as plain lower-case letters and digits ("João Pé" → ["joao", "pe"]). */
function words(name: string): string[] {
	return name
		.toLowerCase()
		.replace(/[ßøłæœđðþı]/g, (c) => spelled[c])
		.normalize('NFD')
		.replace(/[\u0300-\u036f]/g, '')
		.toLowerCase()
		.replace(/['’`´]/g, '')
		.replace(/[^a-z0-9]+/g, ' ')
		.trim()
		.split(' ')
		.filter(Boolean);
}

/**
 * @s to try for a name, best first: "Ana Souza" gives ana.souza, anasouza, ana and
 * ana_souza; a single word gives itself. Only valid ones (a long first word is cut to 20,
 * pairs that don't fit are left out); none for a name without letters.
 */
export function handleCandidates(name: string): string[] {
	const w = words(name);
	if (!w.length) return [];
	const first = w[0];
	const last = w.length > 1 ? w[w.length - 1] : '';
	const out: string[] = [];
	const add = (h: string) => {
		if (handleRe.test(h) && !out.includes(h)) out.push(h);
	};
	if (last) {
		add(`${first}.${last}`);
		add(first + last);
	}
	add(first.slice(0, 20));
	if (last) add(`${first}_${last}`);
	return out;
}

/**
 * The stem numbered @s grow from when every candidate is taken (or a name is too short for
 * one, like "Bo"): the first word, cut to leave room for the number.
 */
export function handleStem(name: string): string {
	const w = words(name);
	return (w[0] ?? '').slice(0, 16);
}

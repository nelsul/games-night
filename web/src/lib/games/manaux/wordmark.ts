// The wordmark's serif, shared by the title (Title.svelte) and the board's plaque, in the
// CSS board and on the 3D board's canvas: Bodoni Moda, MANAUX in 900 and "Banco" in 700
// italic, with only the letters of "Banco MANAUX" (under 2 KB a face).

export const WORDMARK_CSS =
	'https://fonts.googleapis.com/css2?family=Bodoni+Moda:ital,opsz,wght@0,6..96,900;1,6..96,700&text=BancoMANUX&display=swap';

/** The serif with its fallbacks, for a CSS font-family or a canvas font. */
export const SERIF = "'Bodoni Moda', Didot, Georgia, serif";

import adapter from "@sveltejs/adapter-cloudflare";
import { sveltekit } from "@sveltejs/kit/vite";
import { mdsvex } from "mdsvex";
import { toc } from "@mdsvex/plugin-toc";
import { defineConfig } from "vite";
import { fileURLToPath } from "node:url";
import {
	type BundledLanguage,
	createHighlighter,
} from "shiki";

const shiki = await createHighlighter({
	themes: ["gruvbox-light-hard", "gruvbox-dark-hard"],
	langs: [
		"javascript",
		"typescript",
		"bash",
		"sql",
		"go",
		"jsx",
		"tsx",
		"astro",
		"markdown",
		"mdx",
		"html",
		"css",
		"json",
		"svelte",
		"prisma",
	],
});

export default defineConfig({
	resolve: {
		alias: {
			"#lib": fileURLToPath(new URL("./src/lib", import.meta.url)),
		},
	},
	plugins: [
		mdsvex({
			extensions: [".svx"],
			templates: {
				default: new URL(
					"./src/lib/layouts/post.svelte",
					import.meta.url,
				),
			},
			heading_ids: true,
			smart_punctuation: true,
			plugins: [toc({ min_depth: 2, max_depth: 2 })],
			highlight: (code, { lang, inline }) => {
				if (inline) return null;

				const language = lang || "text";
				if (
					language !== "text" &&
					!shiki.getLoadedLanguages().includes(language)
				) {
					return null;
				}

				return shiki.codeToHtml(code, {
					lang: language as BundledLanguage,
					themes: {
						light: "gruvbox-light-hard",
						dark: "gruvbox-dark-hard",
					},
					defaultColor: false,
					tabindex: false,
				});
			},
		}),
		sveltekit({
			compilerOptions: {
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes("node_modules")
						? undefined
						: true,
			},
			adapter: adapter({ platformProxy: { persist: false } }),
		}),
	],
});

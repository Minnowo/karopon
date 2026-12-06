import {defineConfig, Plugin} from 'vite';
import preact from '@preact/preset-vite';
import tailwindcss from '@tailwindcss/vite';

// Vite runs this file in Node; @types/node is not installed, so declare the one global used.
declare const process: {env: Record<string, string | undefined>};

// The UI is built once per language: KAROPON_LANG picks the message file that `@i18n` resolves to
// (src/i18n/<lang>.ts), and the build goes to dist/<lang>/, served by serve.go under /<lang>/.
const lang = process.env.KAROPON_LANG ?? 'en';

if (!/^[a-z]{2,3}$/.test(lang)) {
    throw new Error(`KAROPON_LANG=${lang} is not a language code`);
}

// Sets <html lang> on the dev server's index.html. Built pages get theirs from serve.go.
const htmlLang = (): Plugin => ({
    name: 'karopon-html-lang',
    transformIndexHtml: (html) => html.replace('<html lang="en">', `<html lang="${lang}">`),
});

// https://vitejs.dev/config/
export default defineConfig(({command}) => ({
    plugins: [preact(), tailwindcss(), htmlLang()],
    resolve: {
        // A path starting with / is relative to the project root.
        alias: {'@i18n': `/src/i18n/${lang}.ts`},
    },
    base: command === 'build' ? `/${lang}/` : '/',
    // Dev server only: forward API calls to the Go server started by `make dev-api`.
    server: {
        proxy: {
            '/api': 'http://127.0.0.1:9070',
        },
    },
    build: {
        outDir: `dist/${lang}`,
        rollupOptions: {
            input: {
                main: 'src/index.tsx',
            },
            output: {
                entryFileNames: 'static/[name].js', // main entry point
                chunkFileNames: 'static/[name].js', // code-split chunks
                assetFileNames: 'static/[name][extname]', // static assets (e.g., CSS, images)
            },
        },
    },
}));

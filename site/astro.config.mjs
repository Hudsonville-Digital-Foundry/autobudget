import starlight from '@astrojs/starlight';
import { defineConfig } from 'astro/config';

const site = process.env.SITE_URL || 'https://autobudget.hudsonvilledigital.com';
const base = process.env.BASE_PATH || '/';

const repo = 'https://github.com/Hudsonville-Digital-Foundry/autobudget';

export default defineConfig({
    site,
    base,
    trailingSlash: 'always',
    integrations: [
        starlight({
            title: 'Autobudget 2',
            description:
                'An open source budgeting app that runs your bills account like an escrow account: one number to move each payday, worked out for you.',
            logo: { src: './src/assets/mark.svg', replacesTitle: false },
            favicon: '/favicon.svg',
            social: [{ icon: 'github', label: 'GitHub', href: repo }],
            customCss: ['@fontsource-variable/instrument-sans', './src/styles/docs.css'],
            sidebar: [
                {
                    label: 'Start here',
                    items: [{ label: 'Introduction', slug: 'docs' }, 'docs/how-it-works', 'docs/together', 'docs/spending', 'docs/debts', 'docs/license', 'docs/brand'],
                },
                {
                    label: 'Running it',
                    items: ['docs/self-hosting', 'docs/ai'],
                },
            ],
        }),
    ],
});

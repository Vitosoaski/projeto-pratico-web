import js from '@eslint/js';
import globals from 'globals';
import stylistic from '@stylistic/eslint-plugin';
import html from '@html-eslint/eslint-plugin';

export default [
    // JavaScript do front-end
    {
        files: ['web/**/*.js'],
        ...js.configs.recommended,
        languageOptions: {
            ecmaVersion: 'latest',
            sourceType: 'module',
            globals: globals.browser,
        },
    },
    {
        files: ['web/**/*.js'],
        ...stylistic.configs.customize({
            indent: 4,
            quotes: 'single',
            semi: true,
            arrowParens: true,
            braceStyle: '1tbs',
        }),
    },
    {
        files: ['web/**/*.js'],
        rules: {
            // permite quebrar chamadas longas (ex.: criar(...)) em várias linhas
            '@stylistic/function-paren-newline': 'off',
            '@stylistic/function-call-argument-newline': 'off',
            '@stylistic/list-style': 'off',
            '@stylistic/quote-props': ['error', 'as-needed'],
        },
    },

    // HTML das páginas
    {
        files: ['web/**/*.html'],
        ...html.configs['flat/recommended'],
        rules: {
            ...html.configs['flat/recommended'].rules,
            '@html-eslint/indent': ['error', 4],
            // mantém os atributos de uma tag na mesma linha
            '@html-eslint/attrs-newline': 'off',
        },
    },
];

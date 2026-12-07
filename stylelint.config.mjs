export default {
    extends: ['stylelint-config-standard'],
    plugins: ['@stylistic/stylelint-plugin'],
    rules: {
        // 4 espaços e uma declaração por linha
        '@stylistic/indentation': 4,
        '@stylistic/block-opening-brace-newline-after': 'always',
        '@stylistic/block-closing-brace-newline-before': 'always',
        '@stylistic/declaration-block-semicolon-newline-after': 'always',
        '@stylistic/declaration-block-trailing-semicolon': 'always',
        '@stylistic/declaration-block-single-line-max-declarations': 0,
        '@stylistic/string-quotes': 'double',

        // nomes de classe em português com hífen (ex.: show-linha)
        'selector-class-pattern': '^[a-z][a-z0-9-]*$',

        // nomes de fonte mantêm a grafia original (Georgia, Arial)
        'value-keyword-case': ['lower', { ignoreProperties: ['/^--fonte-/'] }],

        // compara seletores que nunca pegam o mesmo elemento (ex.: #menu a e .alerta-erro a)
        'no-descending-specificity': null,
    },
};

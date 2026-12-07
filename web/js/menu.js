import { api, criar } from './api.js';

// montarMenu pergunta ao servidor quem está logado (GET /api/auth/me)
// e monta os links do topo. Devolve o usuário, ou null se ninguém estiver logado.
export async function montarMenu() {
    const nav = document.getElementById('menu');
    let usuario;
    try {
        usuario = await api('GET', '/api/auth/me');
    } catch {
        usuario = null; // 401: ninguém logado
    }

    const itens = [criar('li', {}, criar('a', { href: '/' }, 'Shows'))];

    if (usuario) {
        itens.push(criar('li', {}, criar('a', { href: '/meus-ingressos.html' }, 'Meus ingressos')));
        if (usuario.papel === 'admin') {
            itens.push(criar('li', {}, criar('a', { href: '/admin.html' }, 'Admin')));
        }
        itens.push(criar('li', { class: 'usuario' }, `Olá, ${usuario.nome.split(' ')[0]}`));
        itens.push(criar('li', {}, criar('button', { type: 'button', onclick: sair }, 'Sair')));
    } else {
        itens.push(criar('li', {}, criar('a', { href: '/login.html' }, 'Entrar')));
    }

    // destaca o link da página atual
    for (const link of itens.map((li) => li.querySelector('a')).filter(Boolean)) {
        if (link.getAttribute('href') === location.pathname) link.setAttribute('aria-current', 'page');
    }

    nav.replaceChildren(criar('ul', {}, ...itens));
    return usuario;
}

async function sair() {
    try {
        await api('POST', '/api/auth/logout');
    } finally {
        window.location.href = '/';
    }
}

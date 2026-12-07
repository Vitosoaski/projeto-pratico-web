import { api, criar, formatarData, formatarPreco, mostrarErro, mostrarSucesso, limparAviso } from './api.js';
import { montarMenu } from './menu.js';

const corpo = document.getElementById('ingressos');
const aviso = document.getElementById('aviso');

const usuario = await montarMenu();
if (!usuario) {
    location.href = '/login.html?volta=/meus-ingressos.html';
} else {
    carregar();
}

async function carregar() {
    try {
        const ingressos = await api('GET', '/api/ingressos');
        if (ingressos.length === 0) {
            corpo.replaceChildren(criar('tr', {},
                criar('td', { colspan: 6, class: 'suave' }, 'Você ainda não comprou ingressos. ',
                    criar('a', { href: '/' }, 'Ver shows'))));
            return;
        }
        corpo.replaceChildren(...ingressos.map(linha));
    } catch (erro) {
        mostrarErro(aviso, erro);
    }
}

function linha(ing) {
    const jaAconteceu = new Date(ing.show_data_hora) <= new Date();
    const botao = jaAconteceu
        ? criar('span', { class: 'suave' }, 'Realizado')
        : criar('button', {
                type: 'button',
                class: 'botao perigo pequeno',
                onclick: () => cancelar(ing),
            }, 'Cancelar');

    return criar('tr', { 'data-id': ing.id },
        criar('td', {}, criar('a', { href: `/show.html?id=${ing.show_id}` }, ing.show_titulo)),
        criar('td', {}, formatarData(ing.show_data_hora)),
        criar('td', {}, ing.setor_nome),
        criar('td', {}, ing.quantidade),
        criar('td', {}, formatarPreco(ing.preco_centavos * ing.quantidade)),
        criar('td', {}, botao),
    );
}

async function cancelar(ing) {
    const ok = confirm(`Cancelar ${ing.quantidade} ingresso(s) de "${ing.show_titulo}" (${ing.setor_nome})?`);
    if (!ok) return;

    limparAviso(aviso);
    try {
        await api('DELETE', `/api/ingressos/${ing.id}`);
        mostrarSucesso(aviso, 'Ingresso cancelado. Os lugares voltaram a ficar disponíveis.');
        await carregar();
    } catch (erro) {
        mostrarErro(aviso, erro);
    }
}

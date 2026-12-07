import { api, criar, formatarData, formatarPreco, mostrarErro } from './api.js';
import { montarMenu } from './menu.js';

const lista = document.getElementById('lista-shows');
const aviso = document.getElementById('aviso');

montarMenu();
carregar();

async function carregar() {
    try {
        const shows = await api('GET', '/api/shows');
        const futuros = shows.filter((s) => new Date(s.data_hora) > new Date());

        if (futuros.length === 0) {
            lista.replaceChildren(criar('li', { class: 'suave' }, 'Nenhum show disponível no momento.'));
            return;
        }
        lista.replaceChildren(...futuros.map(cardDoShow));
    } catch (erro) {
        mostrarErro(aviso, erro);
    } finally {
        lista.setAttribute('aria-busy', 'false');
    }
}

function cardDoShow(show) {
    const precos = show.setores.map((s) => s.preco_centavos);
    const restantes = show.setores.reduce((total, s) => total + s.disponivel, 0);

    let preco = 'Ingressos em breve';
    if (precos.length > 0) {
        preco = restantes === 0 ? 'Esgotado' : `A partir de ${formatarPreco(Math.min(...precos))}`;
    }

    const data = new Date(show.data_hora);
    const dia = data.toLocaleDateString('pt-BR', { day: '2-digit' });
    const mes = data.toLocaleDateString('pt-BR', { month: 'short' }).replace('.', '');
    const hora = data.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });

    // cada show é uma linha da agenda: data | título e local | preço e botão
    return criar('li', {},
        criar('article', { class: 'show-linha' },
            criar('time', { class: 'data', datetime: show.data_hora, title: formatarData(show.data_hora) },
                criar('span', { class: 'dia' }, dia),
                criar('span', { class: 'mes' }, mes)),
            criar('div', { class: 'show-info' },
                criar('h2', {}, show.titulo),
                criar('p', { class: 'artista' }, show.artista),
                criar('p', {}, `${show.local} · ${hora}`)),
            criar('div', { class: 'show-compra' },
                criar('p', { class: restantes === 0 && precos.length > 0 ? 'preco esgotado' : 'preco' }, preco),
                criar('a', { class: 'botao secundario', href: `/show.html?id=${show.id}` }, 'Ver ingressos')),
        ),
    );
}

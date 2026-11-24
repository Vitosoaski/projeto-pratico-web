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

  return criar('li', { class: 'card' },
    criar('h2', {}, show.titulo),
    criar('p', { class: 'suave' }, show.artista),
    criar('p', {}, criar('time', { datetime: show.data_hora }, formatarData(show.data_hora))),
    criar('p', {}, show.local),
    criar('p', { class: 'preco' }, preco),
    criar('a', { class: 'botao', href: `/show.html?id=${show.id}` }, 'Ver ingressos'),
  );
}

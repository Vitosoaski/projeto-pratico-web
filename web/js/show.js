import { api, criar, formatarData, formatarPreco, mostrarErro, mostrarSucesso, limparAviso } from './api.js';
import { montarMenu } from './menu.js';

const aviso = document.getElementById('aviso');
const avisoCompra = document.getElementById('aviso-compra');
const form = document.getElementById('form-compra');
const id = new URLSearchParams(location.search).get('id');

let usuario = null;
let setores = [];

usuario = await montarMenu();
await carregar();

async function carregar() {
    if (!id) {
        mostrarErro(aviso, 'Show não informado.');
        return;
    }
    try {
        const show = await api('GET', `/api/shows/${encodeURIComponent(id)}`);
        setores = show.setores;
        mostrarShow(show);
    } catch (erro) {
        mostrarErro(aviso, erro);
    }
}

function mostrarShow(show) {
    document.title = `${show.titulo} · Ingressos`;
    document.getElementById('titulo').textContent = show.titulo;
    document.getElementById('detalhes').textContent
        = `${show.artista} · ${formatarData(show.data_hora)} · ${show.local}`;
    document.getElementById('descricao').textContent = show.descricao;

    const linhas = setores.map((s) => criar('tr', {},
        criar('td', {}, s.nome),
        criar('td', {}, formatarPreco(s.preco_centavos)),
        criar('td', {}, s.disponivel > 0 ? s.disponivel : criar('span', { class: 'esgotado' }, 'Esgotado')),
    ));
    if (linhas.length === 0) {
        linhas.push(criar('tr', {}, criar('td', { colspan: 3, class: 'suave' }, 'Nenhum setor cadastrado ainda.')));
    }
    document.getElementById('setores').replaceChildren(...linhas);

    const opcoes = setores.map((s) => criar('option',
        s.disponivel > 0 ? { value: s.id } : { value: s.id, disabled: '' },
        `${s.nome} — ${formatarPreco(s.preco_centavos)}${s.disponivel > 0 ? '' : ' (esgotado)'}`));
    const select = form.elements.setor_id;
    const anterior = select.value;
    select.replaceChildren(...opcoes);
    if (anterior) select.value = anterior;
    if (select.selectedOptions[0]?.disabled) {
        select.value = setores.find((s) => s.disponivel > 0)?.id ?? '';
    }

    const temLugar = setores.some((s) => s.disponivel > 0);
    form.querySelector('button').disabled = !temLugar;
    if (!usuario) {
        avisoCompra.className = 'alerta alerta-erro';
        avisoCompra.replaceChildren('Para comprar, ',
            criar('a', { href: linkLogin() }, 'entre na sua conta'), '.');
    }
    atualizarTotal();
    document.getElementById('show').hidden = false;
}

function linkLogin() {
    return `/login.html?volta=${encodeURIComponent(location.pathname + location.search)}`;
}

function atualizarTotal() {
    const setor = setores.find((s) => String(s.id) === form.elements.setor_id.value);
    const qtd = Number(form.elements.quantidade.value);
    document.getElementById('total').textContent = setor ? `Total: ${formatarPreco(setor.preco_centavos * qtd)}` : '';
}

form.addEventListener('change', atualizarTotal);

form.addEventListener('submit', async (evento) => {
    evento.preventDefault();
    const botao = form.querySelector('button');
    limparAviso(avisoCompra);
    botao.disabled = true;

    let ingresso = null;
    let falha = null;
    try {
        ingresso = await api('POST', '/api/ingressos', {
            setor_id: Number(form.elements.setor_id.value),
            quantidade: Number(form.elements.quantidade.value),
        });
    } catch (erro) {
        if (erro.status === 401) {
            location.href = linkLogin();
            return;
        }
        falha = erro;
    }

    // recarrega a disponibilidade dos setores e depois mostra o resultado
    await carregar();
    if (falha) {
        mostrarErro(avisoCompra, falha);
    } else {
        mostrarSucesso(avisoCompra,
            `Compra confirmada: ${ingresso.quantidade} ingresso(s) no setor ${ingresso.setor_nome}.`);
    }
});

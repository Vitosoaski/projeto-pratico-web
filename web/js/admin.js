import { api, criar, formatarData, mostrarErro, mostrarSucesso, limparAviso } from './api.js';
import { montarMenu } from './menu.js';

const aviso = document.getElementById('aviso');
const formShow = document.getElementById('form-show');
const lista = document.getElementById('lista-admin');
const botaoCancelar = document.getElementById('cancelar-edicao');

const usuario = await montarMenu();
if (!usuario) {
    location.href = '/login.html?volta=/admin.html';
} else if (usuario.papel !== 'admin') {
    // o servidor também bloqueia (403); aqui é só para não mostrar uma tela inútil
    mostrarErro(aviso, 'Acesso restrito a administradores.');
} else {
    document.getElementById('painel-admin').hidden = false;
    carregar();
}

// executa uma ação na API e mostra o resultado no aviso do topo
async function executar(acao, mensagemOk) {
    limparAviso(aviso);
    try {
        await acao();
        if (mensagemOk) mostrarSucesso(aviso, mensagemOk);
        await carregar();
        return true;
    } catch (erro) {
        mostrarErro(aviso, erro);
        return false;
    }
}

async function carregar() {
    try {
        const shows = await api('GET', '/api/shows');
        if (shows.length === 0) {
            lista.replaceChildren(criar('p', { class: 'suave' }, 'Nenhum show cadastrado.'));
            return;
        }
        lista.replaceChildren(...shows.map(painelDoShow));
    } catch (erro) {
        mostrarErro(aviso, erro);
    }
}

/* ---------- conversões entre formulário e API ---------- */

// "2026-12-31T20:00" (hora local do navegador) -> ISO com fuso, aceito pela API
function paraISO(valorLocal) {
    return new Date(valorLocal).toISOString();
}

// ISO da API -> "2026-12-31T20:00" para o input datetime-local
function paraInputLocal(iso) {
    const d = new Date(iso);
    const doisDigitos = (n) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${doisDigitos(d.getMonth() + 1)}-${doisDigitos(d.getDate())}`
        + `T${doisDigitos(d.getHours())}:${doisDigitos(d.getMinutes())}`;
}

const reaisParaCentavos = (valor) => Math.round(Number(valor) * 100);
const centavosParaReais = (centavos) => (centavos / 100).toFixed(2);

/* ---------- shows ---------- */

formShow.addEventListener('submit', async (evento) => {
    evento.preventDefault();
    const dados = Object.fromEntries(new FormData(formShow));
    const id = dados.id;
    delete dados.id;
    dados.data_hora = paraISO(dados.data_hora);

    const ok = await executar(
        () => (id ? api('PUT', `/api/shows/${id}`, dados) : api('POST', '/api/shows', dados)),
        id ? 'Show atualizado.' : 'Show criado. Agora adicione os setores.',
    );
    if (ok) sairDaEdicao();
});

botaoCancelar.addEventListener('click', sairDaEdicao);

function editarShow(show) {
    formShow.elements.id.value = show.id;
    formShow.elements.titulo.value = show.titulo;
    formShow.elements.artista.value = show.artista;
    formShow.elements.local.value = show.local;
    formShow.elements.data_hora.value = paraInputLocal(show.data_hora);
    formShow.elements.descricao.value = show.descricao;
    document.getElementById('titulo-form-show').textContent = `Editando: ${show.titulo}`;
    botaoCancelar.hidden = false;
    formShow.scrollIntoView({ behavior: 'smooth' });
}

function sairDaEdicao() {
    formShow.reset();
    formShow.elements.id.value = '';
    document.getElementById('titulo-form-show').textContent = 'Novo show';
    botaoCancelar.hidden = true;
}

function apagarShow(show) {
    if (!confirm(`Apagar o show "${show.titulo}" e todos os seus setores?`)) return;
    executar(() => api('DELETE', `/api/shows/${show.id}`), 'Show apagado.');
}

function painelDoShow(show) {
    return criar('section', { class: 'painel', 'data-show': show.id },
        criar('h3', {}, show.titulo),
        criar('p', { class: 'suave' }, `${show.artista} · ${formatarData(show.data_hora)} · ${show.local}`),
        criar('div', { class: 'acoes' },
            criar('button', { type: 'button', class: 'botao secundario pequeno', onclick: () => editarShow(show) }, 'Editar'),
            criar('button', { type: 'button', class: 'botao perigo pequeno', onclick: () => apagarShow(show) }, 'Apagar'),
        ),
        tabelaSetores(show),
        formNovoSetor(show),
    );
}

/* ---------- setores ---------- */

function tabelaSetores(show) {
    const linhas = show.setores.map((setor) => {
        const nome = criar('input', { type: 'text', value: setor.nome, maxlength: 100, 'aria-label': 'Nome do setor' });
        const preco = criar('input', { type: 'number', min: 0, step: '0.01', value: centavosParaReais(setor.preco_centavos), 'aria-label': 'Preço em reais' });
        const capacidade = criar('input', { type: 'number', min: 1, step: 1, value: setor.capacidade, 'aria-label': 'Capacidade' });

        // PATCH envia só o que mudou
        const salvar = () => {
            const mudancas = {};
            if (nome.value.trim() !== setor.nome) mudancas.nome = nome.value;
            if (reaisParaCentavos(preco.value) !== setor.preco_centavos) mudancas.preco_centavos = reaisParaCentavos(preco.value);
            if (Number(capacidade.value) !== setor.capacidade) mudancas.capacidade = Number(capacidade.value);
            if (Object.keys(mudancas).length === 0) {
                mostrarSucesso(aviso, 'Nada para salvar.');
                return;
            }
            executar(() => api('PATCH', `/api/setores/${setor.id}`, mudancas), `Setor ${setor.nome} atualizado.`);
        };
        const apagar = () => {
            if (!confirm(`Apagar o setor "${setor.nome}"?`)) return;
            executar(() => api('DELETE', `/api/setores/${setor.id}`), 'Setor apagado.');
        };

        return criar('tr', { 'data-setor': setor.id },
            criar('td', {}, nome),
            criar('td', {}, preco),
            criar('td', {}, capacidade),
            criar('td', {}, `${setor.capacidade - setor.disponivel} / ${setor.capacidade}`),
            criar('td', {}, criar('div', { class: 'acoes' },
                criar('button', { type: 'button', class: 'botao pequeno', onclick: salvar }, 'Salvar'),
                criar('button', { type: 'button', class: 'botao perigo pequeno', onclick: apagar }, 'Apagar'),
            )),
        );
    });

    if (linhas.length === 0) {
        linhas.push(criar('tr', {}, criar('td', { colspan: 5, class: 'suave' }, 'Nenhum setor ainda.')));
    }

    return criar('div', { class: 'tabela-rolagem' },
        criar('table', {},
            criar('thead', {}, criar('tr', {},
                criar('th', { scope: 'col' }, 'Setor'),
                criar('th', { scope: 'col' }, 'Preço (R$)'),
                criar('th', { scope: 'col' }, 'Capacidade'),
                criar('th', { scope: 'col' }, 'Vendidos'),
                criar('th', { scope: 'col' }, 'Ações'),
            )),
            criar('tbody', {}, ...linhas),
        ),
    );
}

function formNovoSetor(show) {
    const form = criar('form', { class: 'form-setor' },
        criar('div', { class: 'linha' },
            criar('label', {}, 'Novo setor', criar('input', { type: 'text', name: 'nome', maxlength: 100, required: '' })),
            criar('label', {}, 'Preço (R$)', criar('input', { type: 'number', name: 'preco', min: 0, step: '0.01', required: '' })),
            criar('label', {}, 'Capacidade', criar('input', { type: 'number', name: 'capacidade', min: 1, step: 1, required: '' })),
        ),
        criar('div', { class: 'acoes' }, criar('button', { type: 'submit', class: 'botao secundario' }, 'Adicionar setor')),
    );

    form.addEventListener('submit', (evento) => {
        evento.preventDefault();
        const dados = Object.fromEntries(new FormData(form));
        executar(() => api('POST', `/api/shows/${show.id}/setores`, {
            nome: dados.nome,
            preco_centavos: reaisParaCentavos(dados.preco),
            capacidade: Number(dados.capacidade),
        }), `Setor ${dados.nome} adicionado.`);
    });

    return form;
}

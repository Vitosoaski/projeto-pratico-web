// Funções compartilhadas por todas as páginas para conversar com a API.

// api faz a requisição e devolve o JSON da resposta (ou null quando não há corpo, ex.: 204).
// Se o servidor responder com erro (status >= 400), lança um Error com a mensagem do servidor.
export async function api(metodo, caminho, corpo) {
    const opcoes = {
        method: metodo,
        credentials: 'same-origin', // envia o cookie de sessão
        headers: {},
    };
    if (corpo !== undefined) {
        opcoes.headers['Content-Type'] = 'application/json';
        opcoes.body = JSON.stringify(corpo);
    }

    let resposta;
    try {
        resposta = await fetch(caminho, opcoes);
    } catch {
        throw new Error('Não foi possível conectar ao servidor.');
    }

    const texto = await resposta.text();
    const dados = texto ? JSON.parse(texto) : null;

    if (!resposta.ok) {
        const erro = new Error(dados?.erro || `Erro ${resposta.status}`);
        erro.status = resposta.status;
        throw erro;
    }
    return dados;
}

export function mostrarErro(el, erro) {
    el.className = 'alerta alerta-erro';
    el.textContent = erro instanceof Error ? erro.message : erro;
}

export function mostrarSucesso(el, mensagem) {
    el.className = 'alerta alerta-ok';
    el.textContent = mensagem;
}

export function limparAviso(el) {
    el.className = 'alerta';
    el.textContent = '';
}

const moeda = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' });

export function formatarPreco(centavos) {
    return moeda.format(centavos / 100);
}

export function formatarData(iso) {
    return new Date(iso).toLocaleString('pt-BR', {
        weekday: 'short', day: '2-digit', month: '2-digit', year: 'numeric',
        hour: '2-digit', minute: '2-digit',
    });
}

// criar monta um elemento: criar('a', { href: '/' }, 'Início')
// Usa textContent, então o texto do usuário nunca vira HTML (evita XSS).
export function criar(tag, atributos = {}, ...filhos) {
    const el = document.createElement(tag);
    for (const [nome, valor] of Object.entries(atributos)) {
        if (nome.startsWith('on')) el.addEventListener(nome.slice(2), valor);
        else if (nome === 'class') el.className = valor;
        else el.setAttribute(nome, valor);
    }
    for (const filho of filhos) {
        if (filho == null) continue;
        el.append(filho instanceof Node ? filho : String(filho));
    }
    return el;
}

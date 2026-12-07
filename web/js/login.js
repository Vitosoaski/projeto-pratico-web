import { api, mostrarErro, limparAviso } from './api.js';
import { montarMenu } from './menu.js';

const aviso = document.getElementById('aviso');

montarMenu();

// volta para a página que mandou o usuário fazer login, se houver
function destino() {
    const volta = new URLSearchParams(location.search).get('volta');
    return volta && volta.startsWith('/') && !volta.startsWith('//') ? volta : '/';
}

async function enviar(evento, caminho) {
    evento.preventDefault(); // não recarrega a página: quem envia é o fetch
    const form = evento.target;
    const botao = form.querySelector('button');
    const dados = Object.fromEntries(new FormData(form));

    limparAviso(aviso);
    botao.disabled = true;
    try {
        await api('POST', caminho, dados);
        window.location.href = destino();
    } catch (erro) {
        mostrarErro(aviso, erro);
        botao.disabled = false;
    }
}

document.getElementById('form-login')
    .addEventListener('submit', (e) => enviar(e, '/api/auth/login'));
document.getElementById('form-cadastro')
    .addEventListener('submit', (e) => enviar(e, '/api/auth/cadastro'));

# Ingressos para Shows

Projeto prático da A2 de Desenvolvimento Web. É um site de venda de ingressos: o administrador cadastra os shows e divide cada um em setores com capacidade limitada, e os usuários criam conta, compram ingressos e podem cancelar depois. A parte que deu mais trabalho foi garantir que o sistema nunca venda mais ingressos do que cabem no setor, mesmo quando várias pessoas compram ao mesmo tempo. Quando alguém cancela, os lugares voltam para o estoque.

O código está em https://github.com/Vitosoaski/projeto-pratico-web. O deploy ainda não foi feito.

## Tecnologias

O back-end é em Go 1.27 usando só o `net/http` da biblioteca padrão. Desde a versão 1.22 o roteador do Go já aceita método e parâmetros na rota (`GET /api/shows/{id}`), então não precisei de framework. O banco é PostgreSQL 17, escolhido principalmente pela trava de linha, que é o que impede a venda acima da capacidade. Para acessar o banco usei o `pgx` com SQL escrito à mão, sem ORM, assim cada consulta fica visível no código. As senhas passam pelo `bcrypt` antes de ir para o banco.

O front-end é HTML, CSS e JavaScript puros: as páginas chamam a API com `fetch` e montam o conteúdo mexendo no DOM. Tudo sobe com Docker Compose, e para manter o código em ordem tem os testes em Go (`go test`) e o ESLint com Stylelint no front.

## Como rodar

O jeito mais simples é subir tudo pelo Docker:

```bash
cp .env.example .env    # depois troque a senha do banco no .env
docker compose up -d --build
```

O site fica em http://localhost:8443 (ou https, se você configurar o certificado, explicado mais abaixo). Na primeira vez que o container do Postgres sobe, ele roda os arquivos da pasta `db/` em ordem, criando o banco de testes, as tabelas e alguns dados de exemplo. Se quiser zerar tudo e voltar ao estado inicial, é só derrubar os volumes e subir de novo:

```bash
docker compose down -v
docker compose up -d
```

Enquanto desenvolvia, eu deixava só o banco no Docker e rodava o Go direto na máquina:

```bash
docker compose up -d db
go run . -dev
```

A flag `-dev` faz o servidor ler o HTML, o CSS e o JS da pasta `web/` a cada requisição, então dá para editar e só recarregar a página. Sem ela os arquivos ficam embutidos no binário com `embed`, que é como roda dentro da imagem Docker.

A configuração vem de variáveis de ambiente, todas listadas no `.env.example`. `POSTGRES_USER`, `POSTGRES_PASSWORD` e `POSTGRES_DB` são usadas pelo container do Postgres para criar o banco. `DATABASE_URL` é a conexão do app (no compose ela já é montada apontando para o host `db`), e `TEST_DATABASE_URL` aponta para um banco separado que só os testes usam. `PORT` muda a porta, que por padrão é 8443, e `TLS_CERT` com `TLS_KEY` ligam o HTTPS quando as duas estão definidas.

## HTTPS local

Para ter HTTPS em localhost eu usei o [mkcert](https://github.com/FiloSottile/mkcert), que cria uma autoridade certificadora local que o navegador aceita:

```bash
mkcert -install
mkcert -cert-file certs/cert.pem -key-file certs/key.pem localhost 127.0.0.1
```

Depois é só descomentar estas duas linhas no `.env`:

```
TLS_CERT=certs/cert.pem
TLS_KEY=certs/key.pem
```

O caminho funciona tanto dentro quanto fora do Docker, porque o compose monta a pasta `certs/` em `/app/certs`. Essa pasta está no `.gitignore` e no `.dockerignore`, então a chave não vai parar no GitHub nem na imagem. No deploy essas variáveis não são usadas, já que a própria plataforma de hospedagem cuida do HTTPS e repassa as requisições para o app em HTTP.

## Usuários de exemplo

O seed cria dois usuários para testar: o administrador `admin@ingressos.local`, com senha `admin123`, e a usuária comum `ana@ingressos.local`, com senha `usuario123`. No banco as senhas ficam só como hash (dá para ver em `db/02-seed.sql`). O único jeito de existir um administrador é pelo seed, porque quem se cadastra pelo site sempre entra como usuário comum.

## Como o projeto está organizado

É um monolito: o mesmo programa em Go responde a API e entrega as páginas. Tudo que começa com `/api/` cai nos handlers, que falam com o Postgres e devolvem JSON, e o resto é servido da pasta `web/`.

```
Navegador ──HTTPS──▶ servidor Go (net/http)
                      ├── /api/...  handlers que respondem JSON ──▶ PostgreSQL
                      └── /...      arquivos de web/ (HTML, CSS, JS)
```

O `main.go` lê a configuração, conecta no banco e sobe o servidor, e o `web.go` só embute a pasta `web/` no binário. As rotas, os handlers, os middlewares (login, admin, log e recover) e os testes ficam em `internal/api/`, e as funções com o SQL de cada tabela ficam em `internal/store/`. Os scripts do banco estão em `db/`. O `Dockerfile` faz o build em dois estágios, compilando com a imagem do Go e deixando na imagem final só o binário, e o `docker-compose.yml` define os serviços `db` e `app`.

O site tem cinco páginas. A `index.html` mostra a agenda com os próximos shows, e clicando em um você vai para `show.html?id=`, que mostra os setores com quantos lugares ainda restam e o formulário de compra. A `login.html` serve para entrar ou criar conta, a `meus-ingressos.html` lista o que o usuário comprou com a opção de cancelar, e a `admin.html` é onde o administrador cadastra, edita e apaga shows e setores. Todo `fetch` passa pelo `js/api.js`, que envia o JSON e transforma as respostas de erro em mensagem na tela, e o `js/menu.js` chama `GET /api/auth/me` para descobrir quem está logado e montar o menu de acordo.

## Banco de dados

![Diagrama do banco de dados](docs/banco.png)

O preço fica em centavos, como número inteiro, para fugir dos problemas de arredondamento de número decimal. A tabela `setores` tem um `CHECK (disponivel >= 0 AND disponivel <= capacidade)`, então mesmo que algum bug passasse pelo código o próprio banco recusaria um estoque negativo. Também deixei `ingressos` sem `ON DELETE CASCADE` de propósito: assim o banco não deixa apagar um setor que já vendeu ingresso.

## API

Toda resposta é JSON, e quando dá erro o formato é sempre `{"erro": "mensagem"}`. Requisições com corpo precisam mandar `Content-Type: application/json`, senão voltam 415.

| Método | Rota | Quem pode | Sucesso | Erros |
|---|---|---|---|---|
| POST | `/api/auth/cadastro` | todos | 201, já entra logado | 400, 409 e-mail já usado, 415 |
| POST | `/api/auth/login` | todos | 200 + cookie | 400, 401 |
| POST | `/api/auth/logout` | logado | 204 | 401 |
| GET | `/api/auth/me` | logado | 200 | 401 |
| GET | `/api/shows` | todos | 200, lista com setores | — |
| GET | `/api/shows/{id}` | todos | 200 | 400, 404 |
| POST | `/api/shows` | admin | 201 | 400, 401, 403 |
| PUT | `/api/shows/{id}` | admin | 200 | 400, 401, 403, 404 |
| DELETE | `/api/shows/{id}` | admin | 204 | 401, 403, 404, 409 se já vendeu |
| POST | `/api/shows/{id}/setores` | admin | 201 | 400, 401, 403, 404 |
| PATCH | `/api/setores/{id}` | admin | 200 | 400, 401, 403, 404, 409 se a capacidade ficar menor que o vendido |
| DELETE | `/api/setores/{id}` | admin | 204 | 401, 403, 404, 409 se já vendeu |
| GET | `/api/ingressos` | logado | 200 | 401 |
| POST | `/api/ingressos` | logado | 201 | 400, 401, 404, 409 esgotado ou show já passou |
| DELETE | `/api/ingressos/{id}` | logado | 204 | 401, 404 |

O 401 aparece quando não tem ninguém logado, e o 403 quando um usuário comum tenta usar uma rota de administrador. Uma rota da API que não existe responde 404 em JSON, e um método que a rota não aceita responde 405. Qualquer erro inesperado vira um 500 com mensagem genérica, e o detalhe vai só para o log do servidor; tem também um middleware de `recover` para que um `panic` não derrube a conexão. Um detalhe: tentar cancelar o ingresso de outra pessoa devolve 404 e não 403, para não confirmar que aquele ingresso existe.

## Login e sessão

A senha é guardada como hash bcrypt, e no login o próprio `bcrypt` compara o que foi digitado com o hash. Quando a pessoa entra, o servidor gera um id aleatório de 32 bytes com `crypto/rand`, salva na tabela `sessoes` com validade de 7 dias e manda esse id num cookie chamado `sessao`. O cookie é `HttpOnly`, para o JavaScript da página não conseguir ler, `Secure`, para só trafegar em HTTPS, e `SameSite=Lax`, para o navegador não enviá-lo em POST vindo de outro site. No logout a sessão é apagada do banco, então o cookie antigo para de funcionar na hora.

As rotas protegidas passam pelo middleware `requireAuth`, que procura a sessão no banco e responde 401 se ela não existe ou já expirou. As rotas de admin passam ainda pelo `requireAdmin`, que confere o papel do usuário e responde 403 se não for `admin`.

## Compras ao mesmo tempo

A compra roda dentro de uma transação, e o desconto do estoque é feito com um `UPDATE` que só acontece se a condição for verdadeira:

```sql
UPDATE setores se SET disponivel = disponivel - $2
FROM shows sh
WHERE se.id = $1 AND sh.id = se.show_id
  AND se.disponivel >= $2 AND sh.data_hora > now();
```

Esse `UPDATE` trava a linha do setor. Se duas pessoas compram no mesmo instante, a segunda fica esperando a primeira terminar, e só depois disso o Postgres confere de novo se `disponivel >= quantidade`. Se nenhuma linha foi alterada, quer dizer que o setor esgotou ou o show já aconteceu (as duas dão 409) ou que o setor não existe (404). O ingresso só é inserido depois que o desconto deu certo. Cancelar é outra transação, que apaga o ingresso e soma a quantidade de volta em `disponivel`.

## Testes

Os testes estão em `internal/api/` e usam o `net/http/httptest` contra um banco separado, o `ingressos_test`, que é criado pelo `db/00-test-db.sql`:

```bash
docker compose up -d db
go test ./...
```

Sem a `TEST_DATABASE_URL` definida, os testes que precisam do banco são pulados. Eles passam por cadastro, login, logout e `/me`, pelos casos de 401, 403 e 415, pelo CRUD de shows e setores com cada status esperado, por compras normais, acima do disponível e para show que já passou, pelo cancelamento devolvendo o estoque e pelo `panic` virando 500. O teste de que eu mais gosto é o de concorrência: um setor com capacidade 10 recebe 50 compras ao mesmo tempo, e o resultado tem que ser exatamente 10 respostas 201, 40 respostas 409 e o setor com `disponivel = 0`.

## Padrão de código do front-end

```bash
npm install
npm run lint       # verifica
npm run lint:fix   # corrige o que for automático
```

O ESLint confere o JavaScript e o HTML, e o Stylelint confere o CSS, todos com indentação de 4 espaços. O Node entra só por causa dessas ferramentas, o projeto em si não depende dele.

## Deploy

Ainda não foi feito.

CREATE TABLE usuarios (
    id          SERIAL PRIMARY KEY,
    nome        TEXT NOT NULL,
    email       TEXT NOT NULL UNIQUE,
    senha_hash  TEXT NOT NULL,
    papel       TEXT NOT NULL DEFAULT 'usuario' CHECK (papel IN ('usuario', 'admin')),
    criado_em   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sessoes (
    id          TEXT PRIMARY KEY,
    usuario_id  INT NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    expira_em   TIMESTAMPTZ NOT NULL
);

CREATE TABLE shows (
    id          SERIAL PRIMARY KEY,
    titulo      TEXT NOT NULL,
    artista     TEXT NOT NULL,
    local       TEXT NOT NULL,
    data_hora   TIMESTAMPTZ NOT NULL,
    descricao   TEXT NOT NULL DEFAULT '',
    criado_em   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE setores (
    id              SERIAL PRIMARY KEY,
    show_id         INT NOT NULL REFERENCES shows(id) ON DELETE CASCADE,
    nome            TEXT NOT NULL,
    preco_centavos  INT NOT NULL CHECK (preco_centavos >= 0),
    capacidade      INT NOT NULL CHECK (capacidade > 0),
    disponivel      INT NOT NULL,
    CHECK (disponivel >= 0 AND disponivel <= capacidade)
);

-- sem ON DELETE CASCADE: não deixa apagar setor que já vendeu
CREATE TABLE ingressos (
    id           SERIAL PRIMARY KEY,
    usuario_id   INT NOT NULL REFERENCES usuarios(id),
    setor_id     INT NOT NULL REFERENCES setores(id),
    quantidade   INT NOT NULL CHECK (quantidade BETWEEN 1 AND 4),
    comprado_em  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_setores_show ON setores(show_id);
CREATE INDEX idx_ingressos_usuario ON ingressos(usuario_id);
CREATE INDEX idx_ingressos_setor ON ingressos(setor_id);

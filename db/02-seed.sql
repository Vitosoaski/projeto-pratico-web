-- Dados de exemplo
-- admin@ingressos.local / admin123   (administrador)
-- ana@ingressos.local   / usuario123 (usuária comum)

INSERT INTO usuarios (id, nome, email, senha_hash, papel) VALUES
  (1, 'Administrador', 'admin@ingressos.local', '$2a$10$WSgKgBlSxlqPWC9/WoP7T.ddmoAj7Djs4Wu4l4tNSCcGYpfwDJTHe', 'admin'),
  (2, 'Ana Souza',     'ana@ingressos.local',   '$2a$10$6R4XA.h03qIhR3Z1AhK47umTjmYnSkYakFxFr1AcXDDkmNYWLl1f2', 'usuario');

-- datas relativas a hoje, no horário de Brasília, para os shows estarem sempre no futuro
INSERT INTO shows (id, titulo, artista, local, descricao, data_hora) VALUES
  (1, 'Noite do Rock', 'Banda Trovão', 'Arena Central',
   'Os maiores clássicos do rock nacional. Abertura dos portões às 19h.',
   (date_trunc('day', now() AT TIME ZONE 'America/Sao_Paulo') + interval '20 days 21 hours') AT TIME ZONE 'America/Sao_Paulo'),
  (2, 'Festival de Jazz', 'Quarteto Azul', 'Teatro Municipal',
   'Uma noite de jazz instrumental com participações especiais.',
   (date_trunc('day', now() AT TIME ZONE 'America/Sao_Paulo') + interval '35 days 20 hours') AT TIME ZONE 'America/Sao_Paulo'),
  (3, 'Samba no Parque', 'Grupo Raiz', 'Parque da Cidade',
   'Roda de samba ao ar livre. Evento para toda a família.',
   (date_trunc('day', now() AT TIME ZONE 'America/Sao_Paulo') + interval '50 days 16 hours') AT TIME ZONE 'America/Sao_Paulo');

INSERT INTO setores (id, show_id, nome, preco_centavos, capacidade, disponivel) VALUES
  (1, 1, 'Pista',     12000, 200, 198),
  (2, 1, 'Camarote',  35000,  30,  30),
  (3, 2, 'Balcão',     6000,  50,  50),
  (4, 2, 'Plateia',    9000, 100, 100),
  (5, 2, 'VIP',       20000,   5,   1),  -- quase esgotado
  (6, 3, 'Pista',      5000, 500, 500),
  (7, 3, 'Área VIP',  15000,  80,  80);

-- ingressos da Ana (batem com o "disponivel" acima)
INSERT INTO ingressos (usuario_id, setor_id, quantidade) VALUES
  (2, 1, 2),
  (2, 5, 2),
  (2, 5, 2);

-- como os ids foram fixados, ajusta as sequências para os próximos cadastros
SELECT setval('usuarios_id_seq',  (SELECT max(id) FROM usuarios));
SELECT setval('shows_id_seq',     (SELECT max(id) FROM shows));
SELECT setval('setores_id_seq',   (SELECT max(id) FROM setores));

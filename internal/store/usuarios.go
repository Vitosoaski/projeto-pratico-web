package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrEmailEmUso = errors.New("e-mail já cadastrado")

type Usuario struct {
	ID        int64     `json:"id"`
	Nome      string    `json:"nome"`
	Email     string    `json:"email"`
	SenhaHash string    `json:"-"`
	Papel     string    `json:"papel"`
	CriadoEm  time.Time `json:"criado_em"`
}

func (s *Store) CriarUsuario(ctx context.Context, nome, email, senhaHash string) (Usuario, error) {
	u := Usuario{Nome: nome, Email: email, SenhaHash: senhaHash}
	err := s.db.QueryRow(ctx, `
		INSERT INTO usuarios (nome, email, senha_hash)
		VALUES ($1, $2, $3)
		RETURNING id, papel, criado_em`,
		nome, email, senhaHash,
	).Scan(&u.ID, &u.Papel, &u.CriadoEm)

	// 23505 = violação de UNIQUE no Postgres
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Usuario{}, ErrEmailEmUso
	}
	if err != nil {
		return Usuario{}, err
	}
	return u, nil
}

func (s *Store) UsuarioPorEmail(ctx context.Context, email string) (Usuario, error) {
	var u Usuario
	err := s.db.QueryRow(ctx, `
		SELECT id, nome, email, senha_hash, papel, criado_em
		FROM usuarios WHERE email = $1`, email,
	).Scan(&u.ID, &u.Nome, &u.Email, &u.SenhaHash, &u.Papel, &u.CriadoEm)

	if errors.Is(err, pgx.ErrNoRows) {
		return Usuario{}, ErrNaoEncontrado
	}
	return u, err
}

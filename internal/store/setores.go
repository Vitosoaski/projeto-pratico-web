package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrCapacidadeInsuficiente = errors.New("capacidade menor que ingressos vendidos")

// SetorPatch tem ponteiros para distinguir "não enviado" (nil) de "enviado".
type SetorPatch struct {
	Nome          *string `json:"nome"`
	PrecoCentavos *int    `json:"preco_centavos"`
	Capacidade    *int    `json:"capacidade"`
}

// CriarSetor cria o setor com todos os lugares disponíveis.
func (s *Store) CriarSetor(ctx context.Context, showID int64, se Setor) (Setor, error) {
	// o SELECT ... FROM shows faz o INSERT não inserir nada se o show não existir
	novo, err := lerSetor(s.db.QueryRow(ctx, `
		INSERT INTO setores (show_id, nome, preco_centavos, capacidade, disponivel)
		SELECT id, $2, $3, $4, $4 FROM shows WHERE id = $1
		RETURNING `+colunasSetor,
		showID, se.Nome, se.PrecoCentavos, se.Capacidade))
	if errors.Is(err, pgx.ErrNoRows) {
		return Setor{}, ErrNaoEncontrado
	}
	return novo, err
}

func (s *Store) AtualizarSetor(ctx context.Context, id int64, p SetorPatch) (Setor, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Setor{}, err
	}
	defer tx.Rollback(ctx)

	// trava o setor para nenhuma compra mudar o "disponivel" enquanto recalculamos
	se, err := lerSetor(tx.QueryRow(ctx,
		"SELECT "+colunasSetor+" FROM setores WHERE id = $1 FOR UPDATE", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Setor{}, ErrNaoEncontrado
	}
	if err != nil {
		return Setor{}, err
	}

	if p.Nome != nil {
		se.Nome = *p.Nome
	}
	if p.PrecoCentavos != nil {
		se.PrecoCentavos = *p.PrecoCentavos
	}
	if p.Capacidade != nil {
		vendidos := se.Capacidade - se.Disponivel
		if *p.Capacidade < vendidos {
			return Setor{}, ErrCapacidadeInsuficiente
		}
		se.Capacidade = *p.Capacidade
		se.Disponivel = se.Capacidade - vendidos
	}

	_, err = tx.Exec(ctx, `
		UPDATE setores SET nome = $2, preco_centavos = $3, capacidade = $4, disponivel = $5
		WHERE id = $1`,
		id, se.Nome, se.PrecoCentavos, se.Capacidade, se.Disponivel)
	if err != nil {
		return Setor{}, err
	}
	return se, tx.Commit(ctx)
}

func (s *Store) ApagarSetor(ctx context.Context, id int64) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, "SELECT id FROM setores WHERE id = $1 FOR UPDATE", id).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return err
	}

	var vendidos bool
	err = tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM ingressos WHERE setor_id = $1)", id).Scan(&vendidos)
	if err != nil {
		return err
	}
	if vendidos {
		return ErrTemIngressos
	}

	if _, err := tx.Exec(ctx, "DELETE FROM setores WHERE id = $1", id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

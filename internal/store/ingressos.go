package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	ErrEsgotado    = errors.New("não há ingressos suficientes neste setor (esgotado)")
	ErrShowPassado = errors.New("este show já aconteceu")
)

type Ingresso struct {
	ID            int64     `json:"id"`
	SetorID       int64     `json:"setor_id"`
	Quantidade    int       `json:"quantidade"`
	CompradoEm    time.Time `json:"comprado_em"`
	ShowID        int64     `json:"show_id"`
	ShowTitulo    string    `json:"show_titulo"`
	ShowDataHora  time.Time `json:"show_data_hora"`
	SetorNome     string    `json:"setor_nome"`
	PrecoCentavos int       `json:"preco_centavos"`
}

const consultaIngressos = `
	SELECT i.id, i.setor_id, i.quantidade, i.comprado_em,
	       sh.id, sh.titulo, sh.data_hora, se.nome, se.preco_centavos
	FROM ingressos i
	JOIN setores se ON se.id = i.setor_id
	JOIN shows sh ON sh.id = se.show_id`

func lerIngresso(row pgx.Row) (Ingresso, error) {
	var i Ingresso
	err := row.Scan(&i.ID, &i.SetorID, &i.Quantidade, &i.CompradoEm,
		&i.ShowID, &i.ShowTitulo, &i.ShowDataHora, &i.SetorNome, &i.PrecoCentavos)
	return i, err
}

// ComprarIngresso reserva qtd lugares no setor sem nunca passar da capacidade.
func (s *Store) ComprarIngresso(ctx context.Context, usuarioID, setorID int64, qtd int) (Ingresso, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Ingresso{}, err
	}
	defer tx.Rollback(ctx)

	// Só desconta se ainda houver lugares e o show for no futuro.
	// O UPDATE trava a linha do setor: compras simultâneas esperam na fila
	// e, quando chega a vez delas, a condição é avaliada de novo.
	tag, err := tx.Exec(ctx, `
		UPDATE setores se SET disponivel = disponivel - $2
		FROM shows sh
		WHERE se.id = $1 AND sh.id = se.show_id
		  AND se.disponivel >= $2 AND sh.data_hora > now()`,
		setorID, qtd)
	if err != nil {
		return Ingresso{}, err
	}

	if tag.RowsAffected() == 0 {
		return Ingresso{}, motivoCompraRecusada(ctx, tx, setorID)
	}

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO ingressos (usuario_id, setor_id, quantidade)
		VALUES ($1, $2, $3) RETURNING id`,
		usuarioID, setorID, qtd).Scan(&id)
	if err != nil {
		return Ingresso{}, err
	}

	ing, err := lerIngresso(tx.QueryRow(ctx, consultaIngressos+" WHERE i.id = $1", id))
	if err != nil {
		return Ingresso{}, err
	}
	return ing, tx.Commit(ctx)
}

// motivoCompraRecusada descobre por que o UPDATE da compra não alterou nada.
// Usa a mesma transação: pedir outra conexão ao pool aqui pode travar tudo
// quando muitas compras simultâneas já ocupam todas as conexões.
func motivoCompraRecusada(ctx context.Context, tx pgx.Tx, setorID int64) error {
	var passado bool
	err := tx.QueryRow(ctx, `
		SELECT sh.data_hora <= now()
		FROM setores se JOIN shows sh ON sh.id = se.show_id
		WHERE se.id = $1`, setorID).Scan(&passado)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNaoEncontrado
	case err != nil:
		return err
	case passado:
		return ErrShowPassado
	default:
		return ErrEsgotado
	}
}

func (s *Store) ListarIngressos(ctx context.Context, usuarioID int64) ([]Ingresso, error) {
	rows, err := s.db.Query(ctx,
		consultaIngressos+" WHERE i.usuario_id = $1 ORDER BY sh.data_hora, i.id", usuarioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := []Ingresso{}
	for rows.Next() {
		ing, err := lerIngresso(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, ing)
	}
	return lista, rows.Err()
}

// CancelarIngresso apaga o ingresso do usuário e devolve os lugares ao setor.
func (s *Store) CancelarIngresso(ctx context.Context, usuarioID, id int64) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// o filtro por usuario_id garante que ninguém cancela ingresso de outra pessoa
	var setorID int64
	var qtd int
	err = tx.QueryRow(ctx, `
		DELETE FROM ingressos WHERE id = $1 AND usuario_id = $2
		RETURNING setor_id, quantidade`, id, usuarioID).Scan(&setorID, &qtd)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "UPDATE setores SET disponivel = disponivel + $2 WHERE id = $1", setorID, qtd)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

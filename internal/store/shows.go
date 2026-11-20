package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrTemIngressos = errors.New("existem ingressos vendidos")

type Setor struct {
	ID            int64  `json:"id"`
	ShowID        int64  `json:"show_id"`
	Nome          string `json:"nome"`
	PrecoCentavos int    `json:"preco_centavos"`
	Capacidade    int    `json:"capacidade"`
	Disponivel    int    `json:"disponivel"`
}

type Show struct {
	ID        int64     `json:"id"`
	Titulo    string    `json:"titulo"`
	Artista   string    `json:"artista"`
	Local     string    `json:"local"`
	Descricao string    `json:"descricao"`
	DataHora  time.Time `json:"data_hora"`
	Setores   []Setor   `json:"setores"`
}

const colunasShow = "id, titulo, artista, local, descricao, data_hora"
const colunasSetor = "id, show_id, nome, preco_centavos, capacidade, disponivel"

func lerShow(row pgx.Row) (Show, error) {
	sh := Show{Setores: []Setor{}}
	err := row.Scan(&sh.ID, &sh.Titulo, &sh.Artista, &sh.Local, &sh.Descricao, &sh.DataHora)
	return sh, err
}

func lerSetor(row pgx.Row) (Setor, error) {
	var se Setor
	err := row.Scan(&se.ID, &se.ShowID, &se.Nome, &se.PrecoCentavos, &se.Capacidade, &se.Disponivel)
	return se, err
}

func (s *Store) ListarShows(ctx context.Context) ([]Show, error) {
	rows, err := s.db.Query(ctx, "SELECT "+colunasShow+" FROM shows ORDER BY data_hora, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	shows := []Show{}
	posicao := map[int64]int{} // id do show -> posição na lista
	for rows.Next() {
		sh, err := lerShow(rows)
		if err != nil {
			return nil, err
		}
		posicao[sh.ID] = len(shows)
		shows = append(shows, sh)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// busca todos os setores de uma vez e distribui entre os shows
	rows, err = s.db.Query(ctx, "SELECT "+colunasSetor+" FROM setores ORDER BY preco_centavos, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		se, err := lerSetor(rows)
		if err != nil {
			return nil, err
		}
		i := posicao[se.ShowID]
		shows[i].Setores = append(shows[i].Setores, se)
	}
	return shows, rows.Err()
}

func (s *Store) BuscarShow(ctx context.Context, id int64) (Show, error) {
	sh, err := lerShow(s.db.QueryRow(ctx, "SELECT "+colunasShow+" FROM shows WHERE id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Show{}, ErrNaoEncontrado
	}
	if err != nil {
		return Show{}, err
	}

	rows, err := s.db.Query(ctx,
		"SELECT "+colunasSetor+" FROM setores WHERE show_id = $1 ORDER BY preco_centavos, id", id)
	if err != nil {
		return Show{}, err
	}
	defer rows.Close()

	for rows.Next() {
		se, err := lerSetor(rows)
		if err != nil {
			return Show{}, err
		}
		sh.Setores = append(sh.Setores, se)
	}
	return sh, rows.Err()
}

func (s *Store) CriarShow(ctx context.Context, sh Show) (Show, error) {
	err := s.db.QueryRow(ctx, `
		INSERT INTO shows (titulo, artista, local, descricao, data_hora)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		sh.Titulo, sh.Artista, sh.Local, sh.Descricao, sh.DataHora,
	).Scan(&sh.ID)
	if err != nil {
		return Show{}, err
	}
	sh.Setores = []Setor{}
	return sh, nil
}

func (s *Store) AtualizarShow(ctx context.Context, sh Show) (Show, error) {
	tag, err := s.db.Exec(ctx, `
		UPDATE shows SET titulo = $2, artista = $3, local = $4, descricao = $5, data_hora = $6
		WHERE id = $1`,
		sh.ID, sh.Titulo, sh.Artista, sh.Local, sh.Descricao, sh.DataHora)
	if err != nil {
		return Show{}, err
	}
	if tag.RowsAffected() == 0 {
		return Show{}, ErrNaoEncontrado
	}
	return s.BuscarShow(ctx, sh.ID)
}

// ApagarShow remove o show e seus setores, desde que nenhum ingresso tenha sido vendido.
func (s *Store) ApagarShow(ctx context.Context, id int64) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // não faz nada se o Commit já aconteceu

	// FOR UPDATE trava o show até o fim da transação
	err = tx.QueryRow(ctx, "SELECT id FROM shows WHERE id = $1 FOR UPDATE", id).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return err
	}

	var vendidos bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM ingressos i JOIN setores se ON se.id = i.setor_id
			WHERE se.show_id = $1
		)`, id).Scan(&vendidos)
	if err != nil {
		return err
	}
	if vendidos {
		return ErrTemIngressos
	}

	if _, err := tx.Exec(ctx, "DELETE FROM shows WHERE id = $1", id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type CategoriaRepository struct {
	db *sqlx.DB
}

func NewCategoriaRepository(db *sqlx.DB) *CategoriaRepository {
	return &CategoriaRepository{db: db}
}

func (r *CategoriaRepository) ListActive() ([]model.Categoria, error) {
	var cats []model.Categoria
	err := r.db.Select(&cats, "SELECT * FROM categorias WHERE estatus = 1 ORDER BY categoria")
	return cats, err
}

func (r *CategoriaRepository) ListAll() ([]model.Categoria, error) {
	var cats []model.Categoria
	err := r.db.Select(&cats, "SELECT * FROM categorias ORDER BY categoria")
	return cats, err
}

func (r *CategoriaRepository) FindByID(id int) (*model.Categoria, error) {
	var c model.Categoria
	err := r.db.Get(&c, "SELECT * FROM categorias WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoriaRepository) FindByNombre(nombre string) (*model.Categoria, error) {
	var c model.Categoria
	err := r.db.Get(&c, "SELECT * FROM categorias WHERE categoria = ?", nombre)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoriaRepository) Create(c *model.Categoria) (int64, error) {
	result, err := r.db.Exec("INSERT INTO categorias (categoria, estatus) VALUES (?, ?)", c.Nombre, c.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *CategoriaRepository) Update(c *model.Categoria) error {
	_, err := r.db.Exec("UPDATE categorias SET categoria = ?, estatus = ? WHERE id = ?", c.Nombre, c.Estatus, c.ID)
	return err
}

func (r *CategoriaRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE categorias SET estatus = 0 WHERE id = ?", id)
	return err
}

type SubcategoriaRepository struct {
	db *sqlx.DB
}

func NewSubcategoriaRepository(db *sqlx.DB) *SubcategoriaRepository {
	return &SubcategoriaRepository{db: db}
}

func (r *SubcategoriaRepository) ListActive() ([]model.Subcategoria, error) {
	var subs []model.Subcategoria
	err := r.db.Select(&subs, "SELECT * FROM subcategorias WHERE estatus = 1 ORDER BY subcategoria")
	return subs, err
}

func (r *SubcategoriaRepository) ListAll() ([]model.Subcategoria, error) {
	var subs []model.Subcategoria
	err := r.db.Select(&subs, "SELECT * FROM subcategorias ORDER BY subcategoria")
	return subs, err
}

func (r *SubcategoriaRepository) FindByCategoria(categoriaID int) ([]model.Subcategoria, error) {
	var subs []model.Subcategoria
	err := r.db.Select(&subs, "SELECT * FROM subcategorias WHERE idcategoria = ? AND estatus = 1 ORDER BY subcategoria", categoriaID)
	return subs, err
}

func (r *SubcategoriaRepository) FindByID(id int) (*model.Subcategoria, error) {
	var s model.Subcategoria
	err := r.db.Get(&s, "SELECT * FROM subcategorias WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SubcategoriaRepository) Create(s *model.Subcategoria) (int64, error) {
	result, err := r.db.Exec("INSERT INTO subcategorias (subcategoria, idcategoria, estatus) VALUES (?, ?, ?)", s.Subcategoria, s.IDCategoria, s.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *SubcategoriaRepository) Update(s *model.Subcategoria) error {
	_, err := r.db.Exec("UPDATE subcategorias SET subcategoria = ?, idcategoria = ?, estatus = ? WHERE id = ?", s.Subcategoria, s.IDCategoria, s.Estatus, s.ID)
	return err
}

func (r *SubcategoriaRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE subcategorias SET estatus = 0 WHERE id = ?", id)
	return err
}

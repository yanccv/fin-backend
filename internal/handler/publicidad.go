package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListAllAds(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	adType := r.URL.Query().Get("type")
	var ads []model.Publicidad
	var err error

	if adType == "my" {
		ads, err = h.repos.Publicidad.ListByUser(claims.ID, true)
	} else {
		ads, err = h.repos.Publicidad.ListAll()
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar publicidad")
		return
	}
	respondSuccess(w, ads)
}

func (h *Handlers) ListActiveAds(w http.ResponseWriter, r *http.Request) {
	ads, err := h.repos.Publicidad.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar publicidad")
		return
	}
	respondSuccess(w, ads)
}

func (h *Handlers) CreateAd(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		Titulo         string `json:"titulo" validate:"required"`
		Subtitulo      string `json:"subtitulo,omitempty"`
		Info           string `json:"info,omitempty"`
		Link           string `json:"link,omitempty"`
		Imagen         string `json:"imagen,omitempty"`
		Contacto       string `json:"contacto,omitempty"`
		IDSubcategoria int    `json:"idsubcategoria"`
		IDPpublicidad  int    `json:"idppublicidad"`
		Estatus        int    `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	price, err := h.repos.PublicityPrice.FindByID(req.IDPpublicidad)
	if err != nil {
		respondError(w, http.StatusBadRequest, "precio no encontrado")
		return
	}

	ad := &model.Publicidad{
		Titulo:         req.Titulo,
		Subtitulo:      req.Subtitulo,
		Info:           req.Info,
		Link:           req.Link,
		Imagen:         req.Imagen,
		Contacto:       req.Contacto,
		Dias:           price.Dias,
		Estatus:        req.Estatus,
		IDSubcategoria: req.IDSubcategoria,
		IDPpublicidad:  req.IDPpublicidad,
		IDUsuario:      claims.ID,
	}

	adID, err := h.repos.Publicidad.Create(ad)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar publicidad")
		return
	}
	ad.ID = int(adID)

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Publicidad Guardada",
		Data:    ad,
	})
}

func (h *Handlers) UpdateAd(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		ID             int    `json:"id" validate:"required"`
		Titulo         string `json:"titulo,omitempty"`
		Subtitulo      string `json:"subtitulo,omitempty"`
		Info           string `json:"info,omitempty"`
		Link           string `json:"link,omitempty"`
		Imagen         string `json:"imagen,omitempty"`
		Contacto       string `json:"contacto,omitempty"`
		IDSubcategoria int    `json:"idsubcategoria"`
		IDPpublicidad  int    `json:"idppublicidad"`
		Estatus        int    `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	ad, err := h.repos.Publicidad.FindByID(req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "publicidad no encontrada")
		return
	}

	if req.Titulo != "" {
		ad.Titulo = req.Titulo
	}
	if req.Subtitulo != "" {
		ad.Subtitulo = req.Subtitulo
	}
	if req.Info != "" {
		ad.Info = req.Info
	}
	if req.Link != "" {
		ad.Link = req.Link
	}
	if req.Imagen != "" {
		ad.Imagen = req.Imagen
	}
	if req.Contacto != "" {
		ad.Contacto = req.Contacto
	}
	if req.IDSubcategoria > 0 {
		ad.IDSubcategoria = req.IDSubcategoria
	}
	if req.IDPpublicidad > 0 {
		ad.IDPpublicidad = req.IDPpublicidad
	}
	ad.Estatus = req.Estatus

	if err := h.repos.Publicidad.Update(ad); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar publicidad")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Publicidad Actualizada",
		Data:    ad,
	})
}

func (h *Handlers) DeleteAd(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.repos.Publicidad.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar publicidad")
		return
	}

	respondSuccessMsg(w, "Proceso finalizado con exito")
}

func (h *Handlers) UploadAdFile(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	adID, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		respondError(w, http.StatusBadRequest, "error al procesar archivo")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "archivo requerido")
		return
	}
	defer file.Close()

	path, err := h.svc.File.SaveUpload("publicidad", header.Filename, file)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al subir archivo")
		return
	}

	ad, _ := h.repos.Publicidad.FindByID(adID)
	if ad != nil {
		if ad.Imagen != "" {
			ad.Imagen = ad.Imagen + "," + path
		} else {
			ad.Imagen = path
		}
		h.repos.Publicidad.UpdateImage(adID, ad.Imagen)
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Archivos subidos correctamente",
		Data:    map[string]string{"imagen": path},
	})
}

func (h *Handlers) SearchAds(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	numRowsStr := r.URL.Query().Get("numRows")
	searchPhrase := r.URL.Query().Get("searchPhrase")

	page, _ := strconv.Atoi(pageStr)
	numRows, _ := strconv.Atoi(numRowsStr)
	if page < 1 {
		page = 1
	}
	if numRows < 1 {
		numRows = 10
	}

	result, err := h.repos.Publicidad.Search(page, numRows, searchPhrase)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar publicidad")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    result.Ads,
		Total:   result.Total,
	})
}

func (h *Handlers) ListAllAdPrices(w http.ResponseWriter, r *http.Request) {
	prices, err := h.repos.PublicityPrice.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar precios")
		return
	}
	respondSuccess(w, prices)
}

func (h *Handlers) SaveAdPrice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID            int     `json:"id,omitempty"`
		Dias          int     `json:"dias" validate:"required"`
		Monto         float64 `json:"monto" validate:"required"`
		IDPseccion    int     `json:"idpseccion" validate:"required"`
		IDTpublicidad int     `json:"idtpublicidad" validate:"required"`
		Estatus       int     `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if req.ID > 0 {
		price, err := h.repos.PublicityPrice.FindByID(req.ID)
		if err != nil {
			respondError(w, http.StatusNotFound, "precio no encontrado")
			return
		}
		price.Dias = req.Dias
		price.Monto = req.Monto
		price.IDPseccion = req.IDPseccion
		price.IDTpublicidad = req.IDTpublicidad
		price.Estatus = req.Estatus
		if err := h.repos.PublicityPrice.Update(price); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar precio")
			return
		}
		respondSuccessMsg(w, "Precio Actualizado")
	} else {
		price := &model.Ppublicidad{
			Dias:          req.Dias,
			Monto:         req.Monto,
			IDPseccion:    req.IDPseccion,
			IDTpublicidad: req.IDTpublicidad,
			Estatus:       req.Estatus,
		}
		if _, err := h.repos.PublicityPrice.Create(price); err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar precio")
			return
		}
		respondSuccessMsg(w, "Precio Guardado")
	}
}

func (h *Handlers) DeleteAdPrice(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/publicity-price/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.repos.PublicityPrice.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar precio")
		return
	}

	respondSuccessMsg(w, "Proceso finalizado con exito")
}

func (h *Handlers) CreateAdType(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tpublicidad string `json:"tpublicidad" validate:"required"`
		MaxFiles    int    `json:"maxfiles"`
		MaxWidth    int    `json:"maxwidth"`
		MaxWeightMB int    `json:"maxweightmb"`
		MaxHeight   int    `json:"maxheight"`
		IDServicio  int    `json:"idservicio"`
		Estatus     int    `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	t := &model.Tpublicidad{
		Tpublicidad: req.Tpublicidad,
		MaxFiles:    req.MaxFiles,
		MaxWidth:    req.MaxWidth,
		MaxWeightMB: req.MaxWeightMB,
		MaxHeight:   req.MaxHeight,
		IDServicio:  req.IDServicio,
		Estatus:     req.Estatus,
	}

	if _, err := h.repos.PublicityType.Create(t); err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar tipo de publicidad")
		return
	}

	respondSuccessMsg(w, "Tipo de Publicidad Guardado")
}

func (h *Handlers) SaveAdType(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          int    `json:"id,omitempty"`
		Tpublicidad string `json:"tpublicidad" validate:"required"`
		MaxFiles    int    `json:"maxfiles"`
		MaxWidth    int    `json:"maxwidth"`
		MaxWeightMB int    `json:"maxweightmb"`
		MaxHeight   int    `json:"maxheight"`
		IDServicio  int    `json:"idservicio"`
		Estatus     int    `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if req.ID > 0 {
		existing, err := h.repos.PublicityType.FindByID(req.ID)
		if err != nil {
			respondError(w, http.StatusNotFound, "tipo no encontrado")
			return
		}
		existing.Tpublicidad = req.Tpublicidad
		existing.MaxFiles = req.MaxFiles
		existing.MaxWidth = req.MaxWidth
		existing.MaxWeightMB = req.MaxWeightMB
		existing.MaxHeight = req.MaxHeight
		existing.IDServicio = req.IDServicio
		existing.Estatus = req.Estatus
		if err := h.repos.PublicityType.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar tipo")
			return
		}
	} else {
		t := &model.Tpublicidad{
			Tpublicidad: req.Tpublicidad,
			MaxFiles:    req.MaxFiles,
			MaxWidth:    req.MaxWidth,
			MaxWeightMB: req.MaxWeightMB,
			MaxHeight:   req.MaxHeight,
			IDServicio:  req.IDServicio,
			Estatus:     req.Estatus,
		}
		if _, err := h.repos.PublicityType.Create(t); err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar tipo")
			return
		}
	}

	respondSuccessMsg(w, "Tipo de Publicidad Guardado")
}

func (h *Handlers) DeleteAdType(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/publicity-type/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.repos.PublicityType.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar tipo")
		return
	}

	respondSuccessMsg(w, "Proceso finalizado con exito")
}

func (h *Handlers) ListAdTypes(w http.ResponseWriter, r *http.Request) {
	types, err := h.repos.PublicityType.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar tipos de publicidad")
		return
	}
	respondSuccess(w, types)
}

func (h *Handlers) ListAdPrices(w http.ResponseWriter, r *http.Request) {
	prices, err := h.repos.PublicityPrice.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar precios")
		return
	}
	respondSuccess(w, prices)
}

func (h *Handlers) ListAdSections(w http.ResponseWriter, r *http.Request) {
	sections, err := h.repos.PublicitySeccion.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar secciones")
		return
	}
	respondSuccess(w, sections)
}

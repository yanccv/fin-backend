package handler

import (
	"fmt"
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

	result := make([]map[string]interface{}, 0, len(ads))
	for _, ad := range ads {
		item := map[string]interface{}{
			"id":        ad.ID,
			"titulo":    ad.Titulo,
			"subtitulo": ad.Subtitulo,
			"info":      ad.Info,
			"imagen":    ad.Imagen,
			"link":      ad.Link,
			"contacto":  ad.Contacto,
			"fregistro": ad.FRegistro,
			"factivo":   ad.FActivo,
			"dias":      ad.Dias,
			"estatus":   ad.Estatus,
			"idusuario": ad.IDUsuario,
		}
		if ad.IDSubcategoria > 0 {
			sub, err := h.repos.Subcategoria.FindByID(ad.IDSubcategoria)
			if err == nil {
				item["idsubcategoria"] = sub
			}
		} else {
			item["idsubcategoria"] = nil
		}
		pp, err := h.repos.PublicityPrice.FindFormattedByID(ad.IDPpublicidad)
		if err == nil {
			item["idppublicidad"] = pp
		}
		result = append(result, item)
	}

	respondSuccess(w, result)
}

func (h *Handlers) ListActiveAds(w http.ResponseWriter, r *http.Request) {
	ads, err := h.repos.Publicidad.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar publicidad")
		return
	}
	respondSuccess(w, ads)
}

func adToMap(ad *model.Publicidad, sub *model.Subcategoria, pp *model.PublicidadPrecioFormateado) map[string]interface{} {
	m := map[string]interface{}{
		"id":        ad.ID,
		"titulo":    ad.Titulo,
		"subtitulo": ad.Subtitulo,
		"info":      ad.Info,
		"imagen":    ad.Imagen,
		"link":      ad.Link,
		"contacto":  ad.Contacto,
		"fregistro": ad.FRegistro,
		"factivo":   ad.FActivo,
		"dias":      ad.Dias,
		"estatus":   ad.Estatus,
		"idusuario": ad.IDUsuario,
	}
	if sub != nil {
		m["idsubcategoria"] = sub
	} else {
		m["idsubcategoria"] = nil
	}
	if pp != nil {
		m["idppublicidad"] = pp
	} else {
		m["idppublicidad"] = ad.IDPpublicidad
	}
	return m
}

func extractID(v interface{}) (int, bool) {
	switch val := v.(type) {
	case float64:
		return int(val), true
	case int:
		return val, true
	case bool:
		if val {
			return 1, true
		}
		return 0, true
	case map[string]interface{}:
		if id, ok := val["id"]; ok {
			switch idv := id.(type) {
			case float64:
				return int(idv), true
			case int:
				return idv, true
			}
		}
	}
	return 0, false
}

func (h *Handlers) CreateAd(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	titulo, _ := raw["titulo"].(string)
	subtitulo, _ := raw["subtitulo"].(string)
	info, _ := raw["info"].(string)
	link, _ := raw["link"].(string)
	imagen, _ := raw["imagen"].(string)
	contacto, _ := raw["contacto"].(string)

	idpp, ok := extractID(raw["idppublicidad"])
	if !ok || idpp <= 0 {
		respondError(w, http.StatusBadRequest, "precio de publicidad requerido")
		return
	}

	idsub, _ := extractID(raw["idsubcategoria"])
	estatus, _ := extractID(raw["estatus"])

	price, err := h.repos.PublicityPrice.FindByID(idpp)
	if err != nil {
		respondError(w, http.StatusBadRequest, "precio no encontrado")
		return
	}

	ad := &model.Publicidad{
		Titulo:         titulo,
		Subtitulo:      subtitulo,
		Info:           info,
		Link:           link,
		Imagen:         imagen,
		Contacto:       contacto,
		Dias:           price.Dias,
		Estatus:        estatus,
		IDSubcategoria: idsub,
		IDPpublicidad:  idpp,
		IDUsuario:      claims.ID,
	}

	adID, err := h.repos.Publicidad.Create(ad)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar publicidad")
		return
	}
	ad.ID = int(adID)

	var sub *model.Subcategoria
	if idsub > 0 {
		sub, _ = h.repos.Subcategoria.FindByID(idsub)
	}
	pp, _ := h.repos.PublicityPrice.FindFormattedByID(idpp)
	resp := adToMap(ad, sub, pp)

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Publicidad Guardada",
		Data:    resp,
	})
}

func (h *Handlers) UpdateAd(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	id, ok := extractID(raw["id"])
	if !ok || id <= 0 {
		respondError(w, http.StatusBadRequest, "id requerido")
		return
	}

	ad, err := h.repos.Publicidad.FindByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "publicidad no encontrada")
		return
	}

	if v, ok := raw["titulo"].(string); ok && v != "" {
		ad.Titulo = v
	}
	if v, ok := raw["subtitulo"].(string); ok {
		ad.Subtitulo = v
	}
	if v, ok := raw["info"].(string); ok {
		ad.Info = v
	}
	if v, ok := raw["link"].(string); ok {
		ad.Link = v
	}
	if v, ok := raw["imagen"].(string); ok {
		ad.Imagen = v
	}
	if v, ok := raw["contacto"].(string); ok {
		ad.Contacto = v
	}
	if v, ok := extractID(raw["idsubcategoria"]); ok && v > 0 {
		ad.IDSubcategoria = v
	}
	if v, ok := extractID(raw["idppublicidad"]); ok && v > 0 {
		ad.IDPpublicidad = v
	}
	if v, ok := extractID(raw["estatus"]); ok {
		ad.Estatus = v
	}

	if err := h.repos.Publicidad.Update(ad); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar publicidad")
		return
	}

	var sub *model.Subcategoria
	if ad.IDSubcategoria > 0 {
		sub, _ = h.repos.Subcategoria.FindByID(ad.IDSubcategoria)
	}
	pp, _ := h.repos.PublicityPrice.FindFormattedByID(ad.IDPpublicidad)
	resp := adToMap(ad, sub, pp)

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Publicidad Actualizada",
		Data:    resp,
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

var allowedImageExts = map[string]string{
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"png":  "image/png",
	"gif":  "image/gif",
	"webp": "image/webp",
	"svg":  "image/svg+xml",
}

var allowedVideoExts = map[string]string{
	"mp4":  "video/mp4",
	"mov":  "video/quicktime",
	"avi":  "video/x-msvideo",
	"wmv":  "video/x-ms-wmv",
}

func getAllowedExts() map[string]string {
	all := make(map[string]string, len(allowedImageExts)+len(allowedVideoExts))
	for k, v := range allowedImageExts {
		all[k] = v
	}
	for k, v := range allowedVideoExts {
		all[k] = v
	}
	return all
}

func fileExt(filename string) string {
	idx := strings.LastIndex(filename, ".")
	if idx < 0 {
		return ""
	}
	return strings.ToLower(filename[idx+1:])
}

func (h *Handlers) UploadAdFile(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	adID, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	constraints, err := h.repos.Publicidad.GetUploadConstraints(adID)
	if err != nil {
		respondError(w, http.StatusBadRequest, "publicidad no encontrada")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		respondError(w, http.StatusBadRequest, "error al procesar archivo")
		return
	}

	files := r.MultipartForm.File["files[]"]
	if len(files) == 0 {
		respondError(w, http.StatusBadRequest, "archivo requerido")
		return
	}

	if len(files) > constraints.MaxFiles {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("no puede subir más de %d archivos", constraints.MaxFiles))
		return
	}

	allowedExts := getAllowedExts()
	var totalSize int64
	for _, fh := range files {
		totalSize += fh.Size
		ext := fileExt(fh.Filename)
		if _, ok := allowedExts[ext]; !ok {
			respondError(w, http.StatusBadRequest, fmt.Sprintf("formato de archivo no válido: %s (permite: jpg, jpeg, png, gif, webp, svg, mp4, mov, avi, wmv)", fh.Filename))
			return
		}
	}

	maxBytes := int64(constraints.MaxWeightMB) * 1024 * 1024
	if totalSize > maxBytes {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("el tamaño total no puede exceder %d MB", constraints.MaxWeightMB))
		return
	}

	var paths []string
	for _, fh := range files {
		file, err := fh.Open()
		if err != nil {
			continue
		}
		path, err := h.svc.File.SaveUpload("publicidad", fh.Filename, file)
		file.Close()
		if err != nil {
			continue
		}
		paths = append(paths, path)
	}

	if len(paths) == 0 {
		respondError(w, http.StatusInternalServerError, "error al subir archivos")
		return
	}

	ad, _ := h.repos.Publicidad.FindByID(adID)
	if ad != nil {
		for _, path := range paths {
			if ad.Imagen != "" {
				ad.Imagen = ad.Imagen + "," + path
			} else {
				ad.Imagen = path
			}
		}
		h.repos.Publicidad.UpdateImage(adID, ad.Imagen)
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Archivos subidos correctamente",
		Data:    map[string]string{"imagen": strings.Join(paths, ",")},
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

	result := make([]map[string]interface{}, 0, len(prices))
	for _, p := range prices {
		item := map[string]interface{}{
			"id":      p.ID,
			"dias":    p.Dias,
			"monto":   p.Monto,
			"estatus": p.Estatus,
		}
		if p.IDTpublicidad > 0 {
			t, err := h.repos.PublicityType.FindByID(p.IDTpublicidad)
			if err == nil {
				item["tipo"] = t
			}
		}
		if p.IDPseccion > 0 {
			s, err := h.repos.PublicitySeccion.FindByID(p.IDPseccion)
			if err == nil {
				item["seccion"] = s
			}
		}
		result = append(result, item)
	}

	respondSuccess(w, result)
}

func (h *Handlers) SaveAdPrice(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		ID            int     `json:"id"`
		Dias          int     `json:"dias"`
		Monto         float64 `json:"monto"`
		IDPseccion    int     `json:"idpseccion"`
		IDTpublicidad int     `json:"idtpublicidad"`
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
		price.IDUsuario = claims.ID
		if err := h.repos.PublicityPrice.Update(price); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar precio")
			return
		}
		result := map[string]interface{}{
			"id":      price.ID,
			"dias":    price.Dias,
			"monto":   price.Monto,
			"estatus": price.Estatus,
		}
		if price.IDTpublicidad > 0 {
			t, err := h.repos.PublicityType.FindByID(price.IDTpublicidad)
			if err == nil {
				result["tipo"] = t
			}
		}
		if price.IDPseccion > 0 {
			s, err := h.repos.PublicitySeccion.FindByID(price.IDPseccion)
			if err == nil {
				result["seccion"] = s
			}
		}
		respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: result, Message: "Precio Actualizado"})
	} else {
		price := &model.Ppublicidad{
			Dias:          req.Dias,
			Monto:         req.Monto,
			IDPseccion:    req.IDPseccion,
			IDTpublicidad: req.IDTpublicidad,
			Estatus:       req.Estatus,
			IDUsuario:     claims.ID,
		}
		id, err := h.repos.PublicityPrice.Create(price)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar precio")
			return
		}
		result := map[string]interface{}{
			"id":      int(id),
			"dias":    req.Dias,
			"monto":   req.Monto,
			"estatus": req.Estatus,
		}
		if req.IDTpublicidad > 0 {
			t, err := h.repos.PublicityType.FindByID(req.IDTpublicidad)
			if err == nil {
				result["tipo"] = t
			}
		}
		if req.IDPseccion > 0 {
			s, err := h.repos.PublicitySeccion.FindByID(req.IDPseccion)
			if err == nil {
				result["seccion"] = s
			}
		}
		respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: result, Message: "Precio Guardado"})
	}
}

func (h *Handlers) DeleteAdPrice(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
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
	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	tpublicidad, _ := raw["tpublicidad"].(string)
	if tpublicidad == "" {
		respondError(w, http.StatusBadRequest, "tpublicidad requerido")
		return
	}
	maxFiles, _ := extractID(raw["maxfiles"])
	maxWidth, _ := extractID(raw["maxwidth"])
	maxWeightMB, _ := extractID(raw["maxweightmb"])
	maxHeight, _ := extractID(raw["maxheight"])
	estatus, _ := extractID(raw["estatus"])
	idservicio, _ := extractID(raw["servicio"])
	if idservicio == 0 {
		idservicio, _ = extractID(raw["idservicio"])
	}

	id, _ := extractID(raw["id"])

	if id > 0 {
		existing, err := h.repos.PublicityType.FindByID(id)
		if err != nil {
			respondError(w, http.StatusNotFound, "tipo no encontrado")
			return
		}
		existing.Tpublicidad = tpublicidad
		existing.MaxFiles = maxFiles
		existing.MaxWidth = maxWidth
		existing.MaxWeightMB = maxWeightMB
		existing.MaxHeight = maxHeight
		existing.IDServicio = idservicio
		existing.Estatus = estatus
		if err := h.repos.PublicityType.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar tipo")
			return
		}
		item, err := h.repos.PublicityType.FindByIDWithServicio(id)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al obtener tipo")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Tipo de Publicidad Actualizado",
			Data:    item,
		})
	} else {
		t := &model.Tpublicidad{
			Tpublicidad: tpublicidad,
			MaxFiles:    maxFiles,
			MaxWidth:    maxWidth,
			MaxWeightMB: maxWeightMB,
			MaxHeight:   maxHeight,
			IDServicio:  idservicio,
			Estatus:     estatus,
		}
		newID, err := h.repos.PublicityType.Create(t)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar tipo")
			return
		}
		item, err := h.repos.PublicityType.FindByIDWithServicio(int(newID))
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al obtener tipo")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Tipo de Publicidad Guardado",
			Data:    item,
		})
	}
}

func (h *Handlers) DeleteAdType(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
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
	types, err := h.repos.PublicityType.ListActiveWithServicio()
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

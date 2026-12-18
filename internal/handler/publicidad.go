package handler

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListAllAds(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	adType := r.URL.Query().Get("type")
	var ads []model.Publicidad
	var err error

	if adType == "my" {
		ads, err = h.repos.Publicidad.FindByUser(ctx, claims.ID, true)
	} else {
		ads, err = h.repos.Publicidad.FindAll(ctx)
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
			sub, err := h.repos.Subcategoria.FindByID(ctx, ad.IDSubcategoria)
			if err == nil {
				item["idsubcategoria"] = sub
			}
		} else {
			item["idsubcategoria"] = nil
		}
		pp, err := h.repos.PublicityPrice.FindFormattedByID(ctx, ad.IDPpublicidad)
		if err == nil {
			item["idppublicidad"] = pp
		}
		result = append(result, item)
	}

	respondSuccess(w, result)
}

func (h *Handlers) ListActiveAds(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ads, err := h.repos.Publicidad.FindActive(ctx)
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

	var req struct {
		Titulo         string `json:"titulo" validate:"required,max=500"`
		Subtitulo      string `json:"subtitulo,omitempty"`
		Info           string `json:"info,omitempty"`
		Link           string `json:"link,omitempty"`
		Imagen         string `json:"imagen,omitempty"`
		Contacto       string `json:"contacto,omitempty"`
		IDPpublicidad  int    `json:"idppublicidad" validate:"required"`
		IDSubcategoria int    `json:"idsubcategoria"`
		Estatus        int    `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	idpp := req.IDPpublicidad
	if idpp <= 0 {
		respondError(w, http.StatusBadRequest, "precio de publicidad requerido")
		return
	}

	idsub := req.IDSubcategoria
	estatus := req.Estatus

	price, err := h.repos.PublicityPrice.FindByID(ctx, idpp)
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
		Estatus:        estatus,
		IDSubcategoria: idsub,
		IDPpublicidad:  idpp,
		IDUsuario:      claims.ID,
	}

	adID, err := h.repos.Publicidad.Create(ctx, ad)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar publicidad")
		return
	}
	ad.ID = int(adID)

	var sub *model.Subcategoria
	if idsub > 0 {
		sub, _ = h.repos.Subcategoria.FindByID(ctx, idsub)
	}
	pp, _ := h.repos.PublicityPrice.FindFormattedByID(ctx, idpp)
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

	var req struct {
		ID             int      `json:"id" validate:"required"`
		Titulo         *string  `json:"titulo,omitempty"`
		Subtitulo      *string  `json:"subtitulo,omitempty"`
		Info           *string  `json:"info,omitempty"`
		Link           *string  `json:"link,omitempty"`
		Imagen         *string  `json:"imagen,omitempty"`
		Contacto       *string  `json:"contacto,omitempty"`
		IDPpublicidad  *int     `json:"idppublicidad,omitempty"`
		IDSubcategoria *int     `json:"idsubcategoria,omitempty"`
		Estatus        *int     `json:"estatus,omitempty"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	ad, err := h.repos.Publicidad.FindByID(ctx, req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "publicidad no encontrada")
		return
	}

	if req.Titulo != nil {
		ad.Titulo = *req.Titulo
	}
	if req.Subtitulo != nil {
		ad.Subtitulo = *req.Subtitulo
	}
	if req.Info != nil {
		ad.Info = *req.Info
	}
	if req.Link != nil {
		ad.Link = *req.Link
	}
	if req.Imagen != nil {
		ad.Imagen = *req.Imagen
	}
	if req.Contacto != nil {
		ad.Contacto = *req.Contacto
	}
	if req.IDPpublicidad != nil && *req.IDPpublicidad > 0 {
		ad.IDPpublicidad = *req.IDPpublicidad
	}
	if req.IDSubcategoria != nil && *req.IDSubcategoria > 0 {
		ad.IDSubcategoria = *req.IDSubcategoria
	}
	if req.Estatus != nil {
		ad.Estatus = *req.Estatus
	}

	if err := h.repos.Publicidad.Update(ctx, ad); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar publicidad")
		return
	}

	var sub *model.Subcategoria
	if ad.IDSubcategoria > 0 {
		sub, _ = h.repos.Subcategoria.FindByID(ctx, ad.IDSubcategoria)
	}
	pp, _ := h.repos.PublicityPrice.FindFormattedByID(ctx, ad.IDPpublicidad)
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

	ctx := r.Context()
	if err := h.repos.Publicidad.Delete(ctx, id); err != nil {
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
	ctx := r.Context()

	idStr := chi.URLParam(r, "id")
	adID, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	constraints, err := h.repos.Publicidad.GetUploadConstraints(ctx, adID)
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

	allowedMIMEs := map[string]string{
		"image/jpeg": "image/jpeg",
		"image/png":  "image/png",
		"image/gif":  "image/gif",
		"image/webp": "image/webp",
		"image/svg+xml": "image/svg+xml",
		"video/mp4":  "video/mp4",
		"video/quicktime": "video/quicktime",
		"video/x-msvideo": "video/x-msvideo",
		"video/x-ms-wmv": "video/x-ms-wmv",
	}
	imageMIMEs := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}

	var paths []string
	for _, fh := range files {
		file, err := fh.Open()
		if err != nil {
			continue
		}

		buf := make([]byte, 512)
		n, _ := io.ReadAtLeast(file, buf, 1)
		mimeType := http.DetectContentType(buf[:n])
		if _, ok := allowedMIMEs[mimeType]; !ok {
			file.Close()
			respondError(w, http.StatusBadRequest, fmt.Sprintf("tipo de archivo no permitido: %s", mimeType))
			return
		}

		if imageMIMEs[mimeType] && constraints.MaxWidth > 0 && constraints.MaxHeight > 0 {
			cfg, _, err := image.DecodeConfig(io.MultiReader(bytes.NewReader(buf[:n]), file))
			if err == nil && (cfg.Width > constraints.MaxWidth || cfg.Height > constraints.MaxHeight) {
				file.Close()
				respondError(w, http.StatusBadRequest, fmt.Sprintf(
					"la imagen no puede exceder %dx%d px",
					constraints.MaxWidth, constraints.MaxHeight,
				))
				return
			}
		}

		file.Seek(0, io.SeekStart)
		path, err := h.svc.File.SaveUpload(ctx, "publicidad", fh.Filename, file)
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

	ad, _ := h.repos.Publicidad.FindByID(ctx, adID)
	if ad != nil {
		for _, path := range paths {
			if ad.Imagen != "" {
				ad.Imagen = ad.Imagen + "," + path
			} else {
				ad.Imagen = path
			}
		}
		h.repos.Publicidad.UpdateImage(ctx, adID, ad.Imagen)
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

	ctx := r.Context()
	result, err := h.repos.Publicidad.Search(ctx, page, numRows, searchPhrase)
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
	ctx := r.Context()
	prices, err := h.repos.PublicityPrice.FindAll(ctx)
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
			t, err := h.repos.PublicityType.FindByID(ctx, p.IDTpublicidad)
			if err == nil {
				item["tipo"] = t
			}
		}
		if p.IDPseccion > 0 {
			s, err := h.repos.PublicitySeccion.FindByID(ctx, p.IDPseccion)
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
		Dias          int     `json:"dias" validate:"min=1"`
		Monto         float64 `json:"monto" validate:"required,min=0"`
		IDPseccion    int     `json:"idpseccion" validate:"min=1"`
		IDTpublicidad int     `json:"idtpublicidad" validate:"min=1"`
		Estatus       int     `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	if req.ID > 0 {
		price, err := h.repos.PublicityPrice.FindByID(ctx, req.ID)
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
		if err := h.repos.PublicityPrice.Update(ctx, price); err != nil {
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
			t, err := h.repos.PublicityType.FindByID(ctx, price.IDTpublicidad)
			if err == nil {
				result["tipo"] = t
			}
		}
		if price.IDPseccion > 0 {
			s, err := h.repos.PublicitySeccion.FindByID(ctx, price.IDPseccion)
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
		id, err := h.repos.PublicityPrice.Create(ctx, price)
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
			t, err := h.repos.PublicityType.FindByID(ctx, req.IDTpublicidad)
			if err == nil {
				result["tipo"] = t
			}
		}
		if req.IDPseccion > 0 {
			s, err := h.repos.PublicitySeccion.FindByID(ctx, req.IDPseccion)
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

	ctx := r.Context()
	if err := h.repos.PublicityPrice.Delete(ctx, id); err != nil {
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

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	t := &model.Tpublicidad{
		Tpublicidad: req.Tpublicidad,
		MaxFiles:    req.MaxFiles,
		MaxWidth:    req.MaxWidth,
		MaxWeightMB: req.MaxWeightMB,
		MaxHeight:   req.MaxHeight,
		IDServicio:  req.IDServicio,
		Estatus:     req.Estatus,
	}

	if _, err := h.repos.PublicityType.Create(ctx, t); err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar tipo de publicidad")
		return
	}

	respondSuccessMsg(w, "Tipo de Publicidad Guardado")
}

func (h *Handlers) SaveAdType(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          int    `json:"id"`
		Tpublicidad string `json:"tpublicidad" validate:"required,max=100"`
		MaxFiles    int    `json:"maxfiles"`
		MaxWidth    int    `json:"maxwidth"`
		MaxHeight   int    `json:"maxheight"`
		MaxWeightMB int    `json:"maxweightmb"`
		Estatus     int    `json:"estatus"`
		IDServicio  int    `json:"idservicio"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	idservicio := req.IDServicio

	if req.ID > 0 {
		existing, err := h.repos.PublicityType.FindByID(ctx, req.ID)
		if err != nil {
			respondError(w, http.StatusNotFound, "tipo no encontrado")
			return
		}
		existing.Tpublicidad = req.Tpublicidad
		existing.MaxFiles = req.MaxFiles
		existing.MaxWidth = req.MaxWidth
		existing.MaxWeightMB = req.MaxWeightMB
		existing.MaxHeight = req.MaxHeight
		existing.IDServicio = idservicio
		existing.Estatus = req.Estatus
		if err := h.repos.PublicityType.Update(ctx, existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar tipo")
			return
		}
		item, err := h.repos.PublicityType.FindByIDWithServicio(ctx, req.ID)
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
			Tpublicidad: req.Tpublicidad,
			MaxFiles:    req.MaxFiles,
			MaxWidth:    req.MaxWidth,
			MaxWeightMB: req.MaxWeightMB,
			MaxHeight:   req.MaxHeight,
			IDServicio:  idservicio,
			Estatus:     req.Estatus,
		}
		newID, err := h.repos.PublicityType.Create(ctx, t)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar tipo")
			return
		}
		item, err := h.repos.PublicityType.FindByIDWithServicio(ctx, int(newID))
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

	ctx := r.Context()
	if err := h.repos.PublicityType.Delete(ctx, id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar tipo")
		return
	}

	respondSuccessMsg(w, "Proceso finalizado con exito")
}

func (h *Handlers) ListAdTypes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	types, err := h.repos.PublicityType.ListActiveWithServicio(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar tipos de publicidad")
		return
	}
	respondSuccess(w, types)
}

func (h *Handlers) ListAdPrices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	prices, err := h.repos.PublicityPrice.FindActive(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar precios")
		return
	}
	respondSuccess(w, prices)
}

func (h *Handlers) ListAdSections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sections, err := h.repos.PublicitySeccion.FindActive(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar secciones")
		return
	}
	respondSuccess(w, sections)
}

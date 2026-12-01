package admin

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/blobs"
	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt/core"
)

// treasurePhotoPage serves a hunt's treasure photo.
const treasurePhotoPage action.Path = "/hunts/{id}/treasure_image"

// maxPhoto is the largest treasure photo an admin may upload.
const maxPhoto = 10 << 20

func (deps *Deps) treasureClaimed(visit *action.Visit) {
	id, err := visit.PathID("id")
	if visit.Refused(err) {
		return
	}
	err = markTreasure(deps.tx(visit), id, "Admin", time.Now())
	if visit.Refused(err) {
		return
	}
	visit.Flash("Treasure marked as claimed.")
	visit.Redirect(huntPage.For(id))
}

func (deps *Deps) treasureAvailable(visit *action.Visit) {
	id, err := visit.PathID("id")
	if visit.Refused(err) {
		return
	}
	err = markTreasure(deps.tx(visit), id, "", time.Now())
	if visit.Refused(err) {
		return
	}
	visit.Flash("Treasure marked as available.")
	visit.Redirect(huntPage.For(id))
}

func (deps *Deps) photoForm(visit *action.Visit) {
	hunt, err := deps.loadHunt(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/treasure-image", http.StatusOK, map[string]any{
		"Section": "admin", "Hunt": hunt})
}

func (deps *Deps) photoUpload(visit *action.Visit) {
	hunt, err := deps.loadHunt(visit)
	if visit.Refused(err) {
		return
	}
	err = deps.storePhoto(visit, hunt.ID)
	if refusedPhoto(visit, err, hunt) {
		return
	}
	visit.Flash("Treasure photo saved.")
	visit.Redirect(huntPage.For(hunt.ID))
}

// storePhoto keeps the uploaded image in the object store, and its
// address on the hunt.
func (deps *Deps) storePhoto(visit *action.Visit, huntID int64) error {
	request := visit.Request()
	request.Body = http.MaxBytesReader(visit.Response(), request.Body,
		maxPhoto)
	file, header, err := request.FormFile("treasure_image")
	if err != nil {
		return photoProblem("Choose a photo of at most 10 MB.")
	}
	defer file.Close()
	kind := header.Header.Get("Content-Type")
	if !strings.HasPrefix(kind, "image/") {
		return photoProblem("The treasure photo must be an image.")
	}
	ref, err := deps.Photos.Put(visit.Context(), file, kind)
	if err != nil {
		return err
	}
	return deps.tx(visit).Model(&core.Hunt{ID: huntID}).
		Updates(map[string]any{"treasure_image_key": ref.Hash,
			"treasure_image_type": ref.ContentType}).Error
}

func photoProblem(message string) error {
	return op.Invalid{Fields: map[string]string{"treasure_image": message}}
}

// refusedPhoto shows the upload form again for a photo it cannot keep.
func refusedPhoto(visit *action.Visit, err error, hunt core.Hunt) bool {
	var invalid op.Invalid
	if !errors.As(err, &invalid) {
		return visit.Refused(err)
	}
	visit.Render("admin/treasure-image", http.StatusUnprocessableEntity,
		map[string]any{"Section": "admin", "Hunt": hunt,
			"Error": invalid.Fields["treasure_image"]})
	return true
}

// treasurePhoto serves the photo to an admin, and to a player whose
// adventure on the hunt is complete: the photo gives the spot away.
func (deps *Deps) treasurePhoto(visit *action.Visit) {
	hunt, photo, err := deps.openPhoto(visit)
	if visit.Refused(err) {
		return
	}
	defer photo.Close()
	response := visit.Response()
	response.Header().Set("Content-Type", hunt.TreasureImageType)
	response.Header().Set("Cache-Control", "private, no-store")
	_, _ = io.Copy(response, photo)
}

// openPhoto opens the path's hunt's photo for a viewer who may see it.
func (deps *Deps) openPhoto(
	visit *action.Visit,
) (core.Hunt, io.ReadCloser, error) {
	hunt, err := deps.loadHunt(visit)
	if err == nil {
		err = deps.mayView(visit, hunt)
	}
	if err != nil {
		return hunt, nil, err
	}
	photo, err := deps.Photos.Get(visit.Context(), hunt.TreasureImageKey)
	if errors.Is(err, blobs.ErrNotFound) {
		err = op.NotFound{}
	}
	return hunt, photo, err
}

// mayView answers 404 for anyone who has not earned the photo, as if
// there were none.
func (deps *Deps) mayView(visit *action.Visit, hunt core.Hunt) error {
	viewer, _ := core.ViewerFrom(visit.Context())
	if hunt.TreasureImageKey == "" {
		return op.NotFound{}
	}
	if viewer.User.Admin {
		return nil
	}
	var finished int64
	err := deps.tx(visit).Model(&core.Adventure{}).Where(
		"user_id = ? AND hunt_id = ? AND status = ?", viewer.User.ID,
		hunt.ID, core.Completed).Count(&finished).Error
	if err == nil && finished == 0 {
		return op.NotFound{}
	}
	return err
}

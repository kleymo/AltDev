package handlers

import (
	"altayCTF/internal/utils"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
)

var ErrIntroNotFound = errors.New("intro not found")

func (h Handler) UploadingUserPhoto(
	ctx context.Context, userID, introID int, header *multipart.FileHeader) (string, error) {
	photoPath, err := utils.UploadFile(header, h.config.ImgDefaultPath, h.config.ImgMaxUploadMb*1024*1024)
	if err != nil {
		return "", fmt.Errorf("upload file: %w", err)
	}

	var oldPath sql.NullString
	err = h.db.QueryRowContext(ctx, `
        SELECT PhotoURL FROM TeamIntro WHERE id = $1 AND UserId = $2`,
		introID, userID,
	).Scan(&oldPath)
	if errors.Is(err, sql.ErrNoRows) {
		_ = os.Remove(filepath.Join(h.config.ImgDefaultPath, photoPath))
		return "", ErrIntroNotFound
	}
	if err != nil {
		_ = os.Remove(filepath.Join(h.config.ImgDefaultPath, photoPath))
		return "", fmt.Errorf("select intro: %w", err)
	}

	res, err := h.db.ExecContext(ctx, `
        UPDATE TeamIntro SET PhotoURL = $1, Updated_at = NOW()
        WHERE id = $2 AND UserId = $3`, photoPath, introID, userID)
	if err != nil {
		_ = os.Remove(filepath.Join(h.config.ImgDefaultPath, photoPath))
		return "", fmt.Errorf("update intro: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		_ = os.Remove(filepath.Join(h.config.ImgDefaultPath, photoPath))
		return "", ErrIntroNotFound
	}

	if oldPath.Valid && oldPath.String != "" && oldPath.String != photoPath {
		_ = os.Remove(filepath.Join(h.config.ImgDefaultPath, oldPath.String))
	}

	return photoPath, nil
}

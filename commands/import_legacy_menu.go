package commands

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

type ImportLegacyMenu struct {
	imagesOnly bool
	skipImages bool
}

func (*ImportLegacyMenu) Name() string { return "menu:import-legacy" }
func (*ImportLegacyMenu) Description() string {
	return "Import users and menu data from the legacy Laravel PHP SQLite database"
}

func (*ImportLegacyMenu) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "database-path", Description: "Path to the legacy database.sqlite file", Required: true},
		{Name: "legacy-public-path", Description: "Path to the legacy storage/app/public directory", Required: true},
	}
}

func (c *ImportLegacyMenu) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.imagesOnly, "images-only", false, "Copy collection images without importing database rows")
	flags.BoolVar(&c.skipImages, "skip-images", false, "Import database rows without copying collection images")
}

func (c *ImportLegacyMenu) Run(ctx context.Context, out *console.Console) error {
	if c.imagesOnly && c.skipImages {
		out.Error("Choose either --images-only or --skip-images, not both.")
		return console.Exit(1)
	}

	if !c.imagesOnly {
		if err := importLegacyDatabase(ctx, out.Args[0], out); err != nil {
			return err
		}
	}

	if !c.skipImages {
		copied, skipped, err := copyCollectionImages(out.Args[1])
		if err != nil {
			return err
		}
		out.Infof("Collection images copied: %d; already present: %d.", copied, skipped)
	}

	out.Success("Legacy import finished.")

	return nil
}

type legacyUser struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"password"`
	RememberToken   *string    `json:"remember_token"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

type legacyScreen struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type legacyCollection struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Image     *string    `json:"image"`
	ImageName *string    `json:"image_name"`
	PuffCount *string    `json:"puff_count"`
	Volume    *string    `json:"volume"`
	FontSize  *int16     `json:"font_size"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type legacyColumn struct {
	ID           int64      `json:"id"`
	ScreenID     int64      `json:"screen_id"`
	CollectionID *int64     `json:"collection_id"`
	Name         string     `json:"name"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type legacyItem struct {
	ID           int64      `json:"id"`
	CollectionID int64      `json:"collection_id"`
	Name         string     `json:"name"`
	Active       bool       `json:"active"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

func importLegacyDatabase(ctx context.Context, databasePath string, out *console.Console) error {
	existing, err := db.SelectOne[int64](ctx, "select (select count(*) from users) + (select count(*) from screens) + (select count(*) from collections) + (select count(*) from columns) + (select count(*) from items)")
	if err != nil {
		return err
	}
	if existing > 0 {
		out.Error("The target users/screens/collections/columns/items tables must be empty before importing.")
		return console.Exit(1)
	}

	absolute, err := filepath.Abs(databasePath)
	if err != nil {
		return err
	}
	legacy, err := db.Open(db.Config{URL: "sqlite:" + filepath.ToSlash(absolute) + "?mode=ro", MaxConnections: 1}, sqlite.Driver)
	if err != nil {
		return err
	}
	defer legacy.Close()

	legacyCtx := legacy.Context(ctx)
	users, err := db.Select[legacyUser](legacyCtx, "select id, name, email, email_verified_at, password, remember_token, created_at, updated_at from users order by id")
	if err != nil {
		return fmt.Errorf("read legacy users: %w", err)
	}
	screens, err := db.Select[legacyScreen](legacyCtx, "select id, name, created_at, updated_at from screens order by id")
	if err != nil {
		return fmt.Errorf("read legacy screens: %w", err)
	}
	collections, err := db.Select[legacyCollection](legacyCtx, "select id, name, image, image_name, puff_count, volume, font_size, created_at, updated_at from collections order by id")
	if err != nil {
		return fmt.Errorf("read legacy collections: %w", err)
	}
	columns, err := db.Select[legacyColumn](legacyCtx, "select id, screen_id, collection_id, name, created_at, updated_at from columns order by id")
	if err != nil {
		return fmt.Errorf("read legacy columns: %w", err)
	}
	items, err := db.Select[legacyItem](legacyCtx, "select items.id, items.collection_id, items.name, items.active, items.created_at, items.updated_at from items join collections on collections.id = items.collection_id order by items.id")
	if err != nil {
		return fmt.Errorf("read legacy items: %w", err)
	}
	orphanedItems, err := db.SelectOne[int64](legacyCtx, "select count(*) from items left join collections on collections.id = items.collection_id where collections.id is null")
	if err != nil {
		return fmt.Errorf("count orphaned legacy items: %w", err)
	}

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, row := range users {
			if _, err := db.Exec(ctx, "insert into users (id, name, email, email_verified_at, password, remember_token, created_at, updated_at) values (?, ?, ?, ?, ?, ?, ?, ?)", row.ID, row.Name, row.Email, row.EmailVerifiedAt, row.Password, row.RememberToken, row.CreatedAt, row.UpdatedAt); err != nil {
				return err
			}
		}
		for _, row := range screens {
			if _, err := db.Exec(ctx, "insert into screens (id, name, created_at, updated_at) values (?, ?, ?, ?)", row.ID, row.Name, row.CreatedAt, row.UpdatedAt); err != nil {
				return err
			}
		}
		for _, row := range collections {
			if _, err := db.Exec(ctx, "insert into collections (id, name, image, image_name, puff_count, volume, font_size, created_at, updated_at) values (?, ?, ?, ?, ?, ?, ?, ?, ?)", row.ID, row.Name, row.Image, row.ImageName, row.PuffCount, row.Volume, row.FontSize, row.CreatedAt, row.UpdatedAt); err != nil {
				return err
			}
		}
		for _, row := range columns {
			if _, err := db.Exec(ctx, "insert into columns (id, screen_id, collection_id, name, created_at, updated_at) values (?, ?, ?, ?, ?, ?)", row.ID, row.ScreenID, row.CollectionID, row.Name, row.CreatedAt, row.UpdatedAt); err != nil {
				return err
			}
		}
		for _, row := range items {
			if _, err := db.Exec(ctx, "insert into items (id, collection_id, name, active, created_at, updated_at) values (?, ?, ?, ?, ?, ?)", row.ID, row.CollectionID, row.Name, row.Active, row.CreatedAt, row.UpdatedAt); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}

	out.Linef("Imported %d users, %d screens, %d columns, %d collections, and %d items.", len(users), len(screens), len(columns), len(collections), len(items))
	out.Warnf("Skipped %d orphaned items.", orphanedItems)

	return nil
}

func copyCollectionImages(legacyPublicPath string) (copied, skipped int, err error) {
	source := filepath.Join(legacyPublicPath, "collection-images")
	destination := filepath.Join("storage", "app", "public", "collection-images")
	if info, err := os.Stat(source); err != nil || !info.IsDir() {
		return 0, 0, nil
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return 0, 0, err
	}

	err = filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == source {
			return nil
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if _, err := os.Stat(target); err == nil {
			skipped++
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}

		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, contents, 0o644); err != nil {
			return err
		}
		copied++

		return nil
	})

	return copied, skipped, err
}

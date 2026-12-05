package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func menuGraph(client interface {
	Create(any, ...any) any
}) {
}

func TestGuestsAreRedirectedFromTheDashboardButTheViewerIsPublic(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/dashboard").AssertRedirect("/login")
	client.Get("/").AssertOK().AssertInertia("Viewer/Index")
}

func TestUsersCanManageScreensColumnsCollectionsAndItems(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	response := browser.Post("/screens", url.Values{"name": {"Main Screen"}})
	screen, err := model.Query[models.Screen]().WhereEq("name", "Main Screen").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirect(fmt.Sprintf("/screens/%d", screen.ID))
	client.AssertDatabaseHas("screens", db.Values{"name": "Main Screen"})

	collection := client.Create(factories.Collection, func(c *models.Collection) { c.Name = "Disposables" })
	browser.From(fmt.Sprintf("/screens/%d", screen.ID)).Post(fmt.Sprintf("/screens/%d/columns", screen.ID), url.Values{
		"name":          {"Center"},
		"collection_id": {fmt.Sprint(collection.ID)},
	}).AssertRedirectBack()
	client.AssertDatabaseHas("columns", db.Values{"screen_id": screen.ID, "collection_id": collection.ID, "name": "Center"})

	browser.From(fmt.Sprintf("/collections/%d", collection.ID)).Post(fmt.Sprintf("/collections/%d/items", collection.ID), url.Values{
		"name": {"Watermelon Ice"},
	}).AssertRedirectBack()
	client.AssertDatabaseHas("items", db.Values{"collection_id": collection.ID, "name": "Watermelon Ice", "active": true})

	item, err := model.Query[models.Item]().WhereEq("name", "Watermelon Ice").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	browser.From(fmt.Sprintf("/collections/%d", collection.ID)).PatchJSON(fmt.Sprintf("/items/%d", item.ID), map[string]any{"active": false}).
		AssertRedirectBack()
	client.AssertDatabaseHas("items", db.Values{"id": item.ID, "active": false})
}

func TestUsersCanReorderCollectionItems(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	collection := client.Create(factories.Collection)
	first := client.Create(factories.Item.For("collection", collection), func(i *models.Item) { i.Name = "First"; i.SortOrder = 0 })
	second := client.Create(factories.Item.For("collection", collection), func(i *models.Item) { i.Name = "Second"; i.SortOrder = 1 })
	third := client.Create(factories.Item.For("collection", collection), func(i *models.Item) { i.Name = "Third"; i.SortOrder = 2 })

	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/collections/%d/items/order", collection.ID), map[string]any{
		"item_ids": []int64{third.ID, first.ID, second.ID},
	}).AssertValid()

	items, err := model.Query[models.Item]().WhereEq("collection_id", collection.ID).OrderBy("sort_order").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	gotIDs := []int64{items[0].ID, items[1].ID, items[2].ID}
	wantIDs := []int64{third.ID, first.ID, second.ID}
	for i := range wantIDs {
		if gotIDs[i] != wantIDs[i] || items[i].SortOrder != int32(i) {
			t.Fatalf("items are %v with orders %d/%d/%d, want %v ordered 0/1/2", gotIDs, items[0].SortOrder, items[1].SortOrder, items[2].SortOrder, wantIDs)
		}
	}
}

func TestItemOrderMustMatchTheCollection(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	collection := client.Create(factories.Collection)
	otherCollection := client.Create(factories.Collection)
	item := client.Create(factories.Item.For("collection", collection), func(i *models.Item) { i.SortOrder = 0 })
	foreignItem := client.Create(factories.Item.For("collection", otherCollection), func(i *models.Item) { i.SortOrder = 0 })

	client.PatchJSON(fmt.Sprintf("/collections/%d/items/order", collection.ID), map[string]any{"item_ids": []int64{item.ID}}).
		AssertUnauthorized()

	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/collections/%d/items/order", collection.ID), map[string]any{
		"item_ids": []int64{item.ID, foreignItem.ID},
	}).AssertUnprocessable().AssertInvalid("item_ids")
	client.AssertDatabaseHas("items", db.Values{"id": item.ID, "sort_order": 0})
	client.AssertDatabaseHas("items", db.Values{"id": foreignItem.ID, "sort_order": 0})
}

func TestDeletingAScreenCascadesItsColumns(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	screen := client.Create(factories.Screen)
	collection := client.Create(factories.Collection)
	column := client.Create(factories.Column.For("screen", screen).For("collection", collection))

	client.ActingAs(&user).Delete(fmt.Sprintf("/screens/%d", screen.ID)).AssertRedirect("/dashboard")
	client.AssertDatabaseMissing("screens", db.Values{"id": screen.ID})
	client.AssertDatabaseMissing("columns", db.Values{"id": column.ID})
}

func TestDeletingACollectionDeletesItemsAndUnassignsColumns(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	screen := client.Create(factories.Screen)
	collection := client.Create(factories.Collection)
	column := client.Create(factories.Column.For("screen", screen).For("collection", collection))
	item := client.Create(factories.Item.For("collection", collection))

	client.ActingAs(&user).Delete(fmt.Sprintf("/collections/%d", collection.ID)).AssertRedirect("/dashboard")
	client.AssertDatabaseMissing("collections", db.Values{"id": collection.ID})
	client.AssertDatabaseMissing("items", db.Values{"id": item.ID})
	client.AssertDatabaseHas("columns", db.Values{"id": column.ID, "collection_id": nil})
}

func TestUsersCanUpdateCollectionSettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	collection := client.Create(factories.Collection)

	client.ActingAs(&user).From("/collections/1").PatchJSON("/collections/"+fmt.Sprint(collection.ID), map[string]any{
		"name":       "Updated Collection",
		"puff_count": "50k",
		"volume":     "<b>2 for $25</b>",
		"font_size":  42,
	}).AssertValid()

	client.AssertDatabaseHas("collections", db.Values{
		"id":         collection.ID,
		"name":       "Updated Collection",
		"puff_count": "50k",
		"volume":     "<b>2 for $25</b>",
		"font_size":  42,
	})
}

func TestViewerMutationsArePublic(t *testing.T) {
	client := tests.New(t)

	client.Post("/viewer/screens", url.Values{"name": {"Public Screen"}}).AssertValid()
	screen, err := model.Query[models.Screen]().WhereEq("name", "Public Screen").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	collection := client.Create(factories.Collection, func(c *models.Collection) { c.Name = "Public Collection" })
	client.Post(fmt.Sprintf("/viewer/screens/%d/columns", screen.ID), url.Values{
		"name":          {"Public Column"},
		"collection_id": {fmt.Sprint(collection.ID)},
	}).AssertValid()
	column, err := model.Query[models.Column]().WhereEq("name", "Public Column").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.PatchJSON(fmt.Sprintf("/viewer/columns/%d", column.ID), map[string]any{"collection_id": nil}).AssertValid()
	client.AssertDatabaseHas("columns", db.Values{"id": column.ID, "collection_id": nil})

	client.Post(fmt.Sprintf("/viewer/collections/%d/items", collection.ID), url.Values{"name": {"Public Item"}}).AssertValid()
	item, err := model.Query[models.Item]().WhereEq("name", "Public Item").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PatchJSON(fmt.Sprintf("/viewer/items/%d", item.ID), map[string]any{"active": false}).AssertValid()
	client.AssertDatabaseHas("items", db.Values{"id": item.ID, "active": false})
}

func TestViewerCanCreateACollectionWithAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))

	client.Upload("/viewer/collections", url.Values{
		"name":      {"Image Collection"},
		"font_size": {"32"},
	}, webtest.FakeImage("image", "collection.png", 32, 32)).AssertValid()

	collection, err := model.Query[models.Collection]().WhereEq("name", "Image Collection").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if collection.Image == nil || collection.ImageName == nil || *collection.ImageName != "collection.png" {
		t.Fatalf("collection image is %v/%v, want a stored path and collection.png", collection.Image, collection.ImageName)
	}
	client.Disk("public").AssertExists(*collection.Image)
}

func TestManagementRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Post("/screens", url.Values{"name": {"Nope"}}).AssertRedirect("/login")
	client.AssertDatabaseCount("screens", 0)
}

func TestValidationRejectsBlankResourceNames(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/dashboard").Post("/screens", url.Values{"name": {""}}).
		AssertRedirectBackWithErrors("name")
	client.AssertDatabaseCount("screens", 0)
}

func TestTheDashboardRendersTheMenuGraph(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	screen := client.Create(factories.Screen, func(s *models.Screen) { s.Name = "Front Counter" })
	collection := client.Create(factories.Collection, func(c *models.Collection) { c.Name = "Beast Mode" })
	client.Create(factories.Column.For("screen", screen).For("collection", collection), func(c *models.Column) { c.Name = "Left" })
	client.Create(factories.Item.For("collection", collection), func(i *models.Item) { i.Name = "Blue Razz" })

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertInertia("Dashboard").
		AssertProp("screens.0.name", "Front Counter").
		AssertProp("screens.0.columns.0.collection.items.0.name", "Blue Razz").
		AssertProp("collections.0.columns.0.screen.name", "Front Counter")
}

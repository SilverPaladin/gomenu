package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Screen = factory.New(func(fake *factory.Faker) models.Screen {
	return models.Screen{Name: fake.Words(2)}
})

var Collection = factory.New(func(fake *factory.Faker) models.Collection {
	return models.Collection{Name: fake.Words(2)}
})

var Column = factory.New(func(fake *factory.Faker) models.Column {
	return models.Column{Name: fake.Words(2)}
}).For("screen", Screen)

var Item = factory.New(func(fake *factory.Faker) models.Item {
	return models.Item{Name: fake.Words(3)}
}).For("collection", Collection)

func Inactive(_ *factory.Faker, item *models.Item) {
	item.Active = false
}

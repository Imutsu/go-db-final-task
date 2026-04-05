package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// openTestDB открывает тестовую БД.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	err = db.Ping()
	require.NoError(t, err)

	return db
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// Добавляем новую посылку и проверяем, что ошибки нет,
	// а id реально был создан.
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// Сохраняем id в исходную структуру,
	// чтобы потом сравнивать её с тем, что лежит в БД.
	parcel.Number = id

	// get
	// Читаем добавленную посылку обратно из БД.
	storedParcel, err := store.Get(id)
	require.NoError(t, err)

	// Проверяем, что все поля совпали.
	require.Equal(t, parcel.Number, storedParcel.Number)
	require.Equal(t, parcel.Client, storedParcel.Client)
	require.Equal(t, parcel.Status, storedParcel.Status)
	require.Equal(t, parcel.Address, storedParcel.Address)
	require.Equal(t, parcel.CreatedAt, storedParcel.CreatedAt)

	// delete
	// Удаляем посылку и убеждаемся, что ошибки нет.
	err = store.Delete(id)
	require.NoError(t, err)

	// После удаления запись не должна находиться.
	_, err = store.Get(id)
	require.Error(t, err)
	require.Equal(t, sql.ErrNoRows, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// set address
	// Меняем адрес у только что созданной посылки.
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// check
	// Проверяем, что адрес действительно изменился.
	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, storedParcel.Address)

	// Чистим за собой тестовые данные.
	err = store.Delete(id)
	require.NoError(t, err)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// set status
	// Меняем статус с registered на sent.
	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	// check
	// Проверяем, что статус реально обновился.
	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, storedParcel.Status)

	// После смены статуса обычным Delete удалить уже нельзя,
	// потому что разрешено удалять только registered.
	// Поэтому удалим запись напрямую, чтобы не оставлять мусор в БД.
	_, err = db.Exec(`DELETE FROM parcel WHERE number = ?`, id)
	require.NoError(t, err)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)

	// Проверяем, что вернулось столько же посылок, сколько добавили.
	require.Len(t, storedParcels, len(parcels))

	// check
	for _, parcel := range storedParcels {
		// Проверяем, что посылка действительно есть среди добавленных.
		expectedParcel, ok := parcelMap[parcel.Number]
		require.True(t, ok)

		// Проверяем значения полей.
		require.Equal(t, expectedParcel.Number, parcel.Number)
		require.Equal(t, expectedParcel.Client, parcel.Client)
		require.Equal(t, expectedParcel.Status, parcel.Status)
		require.Equal(t, expectedParcel.Address, parcel.Address)
		require.Equal(t, expectedParcel.CreatedAt, parcel.CreatedAt)
	}

	// Удаляем тестовые данные.
	for _, parcel := range parcels {
		err = store.Delete(parcel.Number)
		require.NoError(t, err)
	}
}

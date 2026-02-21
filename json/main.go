package main

import (
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"os"
)

// BadUserV1 — старая версия структуры без поля Email.
// При чтении JSON с дополнительными полями они игнорируются (теряются).
type BadUserV1 struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// GoodUserV1 — улучшенная версия структуры.
// Использует custom UnmarshalJSON/MarshalJSON для сохранения неизвестных полей.
// Это позволяет сохранять данные, которые мы не знаем о структуре,
// и восстанавливать их при повторной сохранении.
type GoodUserV1 struct {
	Name    string         `json:"name"`
	Age     int            `json:"age"`
	Unknown jsontext.Value `json:",unknown"` // для сохранения неизвестных полей
}

// UserV2 — новая версия структуры с добавленным полем Email.
// Демонстрирует, как добавление нового поля влияет на совместимость с версией V1.
type UserV2 struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"` // новое поле
	// По-хорошему, не надо терять это поле, чтобы иметь возможность развивать структуру и дальше
	// Unknown jsontext.Value `json:",unknown"` // для сохранения неизвестных полей
}

const filename = "user.json"

func main() {
	fmt.Println("=== Демонстрация JSON Backward Compatibility ===")

	user := UserV2{
		Name:  "Alice",
		Age:   30,
		Email: "alice@example.com",
	}

	fmt.Println("Сценарий 1: Потеря данных при игнорировании неизвестных полей")
	fmt.Println("─────────────────────────────────────────────────────────────")
	scenario1(user)

	print("\n=======\n\n")

	fmt.Println("Сценарий 2: Сохранение данных с помощью неизвестных полей")
	fmt.Println("──────────────────────────────────────────────────────────")
	scenario2(user)
}

// scenario1 демонстрирует проблему потери данных при использовании BadUserV1.
// BadUserV1 не сохраняет неизвестные поля, поэтому при чтении V2 как V1 и обратной записи
// новые поля теряются навсегда.
func scenario1(user UserV2) {
	// Сохраняем V2 (содержит все поля: name, age, email).
	save(user)
	fmt.Println("1. UserV2 сохранён в файл (с email)")

	// Читаем как V1 (BadUserV1 игнорирует неизвестное поле email).
	// Email будет потерян на этапе десериализации.
	uV1, _ := read[BadUserV1]()
	fmt.Printf("2. Чтение как V1 (BadUserV1): %+v\n", uV1)
	fmt.Println("   Email потерян при десериализации!")

	// Проверяем, что данные на диске полные (содержат email).
	uV2, _ := read[UserV2]()
	fmt.Printf("3. На диске всё ещё: %+v\n", uV2)

	// Сохраняем V1 обратно (без email) — перезаписываем файл.
	// Email был потерян на этапе чтения в переменную uV1.
	save(uV1)
	fmt.Println("4. Сохранили V1 обратно в файл (без email)")

	// Читаем снова как V2 — email больше не восстановится (данные потеряны).
	uV2, _ = read[UserV2]()
	fmt.Printf("5. Чтение как V2 после сохранения V1: %+v\n", uV2)
	fmt.Println("   Email потерян НАВСЕГДА! Данные не восстановить.")
}

// scenario2 демонстрирует решение проблемы с использованием GoodUserV1.
// GoodUserV1 сохраняет неизвестные поля в поле Unknown, обеспечивая backward compatibility.
// Новые поля не теряются даже при чтении как старой версией и обратной записи.
func scenario2(user UserV2) {
	// Снова сохраняем свежие V2 данные.
	save(user)
	fmt.Println("1. Пользователь V2 сохранён в файл (с email)")

	// Читаем как GoodUserV1, которая сохраняет неизвестные поля в поле Unknown.
	// Email теперь сохранится в поле Unknown (не будет потерян).
	uV1WithUnknown, _ := read[GoodUserV1]()
	fmt.Printf("2. Чтение как V1 (GoodUserV1): %+v\n", uV1WithUnknown)
	fmt.Println("   ✓ Email сохранён в поле Unknown!")

	// Изменяем Age и сохраняем обратно.
	// Неизвестные поля (email) сохранятся в файл вместе с изменённым Age.
	uV1WithUnknown.Age = 31
	save(uV1WithUnknown)
	fmt.Println("3. Сохранили V1 обратно в файл (изменили Age на 31)")
	fmt.Println("   Неизвестные поля сохранены в файл!")

	// Читаем как V2 — email восстановился из Unknown полей!
	// Данные не были потеряны благодаря сохранению неизвестных полей.
	uV2, _ := read[UserV2]()
	fmt.Printf("4. Чтение как V2 после сохранения V1: %+v\n", uV2)
	fmt.Println("   ✓ Email на месте! Age обновлён! Все данные сохранены.")
}

func save[T any](user T) error {
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}
	return os.WriteFile(filename, data, 0644)
}

func read[T any]() (T, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("read file: %w", err)
	}
	var user T
	if err := json.Unmarshal(data, &user); err != nil {
		var zero T
		return zero, fmt.Errorf("unmarshal user: %w", err)
	}
	return user, nil
}

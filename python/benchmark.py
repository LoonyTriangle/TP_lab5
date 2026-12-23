"""Бонусный эксперимент: замер времени сериализации (раздел 6.2)."""

import time

from python.models import Address, Product, User
from python.serializers import to_dict

N_OBJECTS = 10_000
N_RUNS = 3
WARMUP = 200


def build_users(n: int) -> list:
    """Создаёт список из n объектов User с вложенными данными."""
    users = []
    for _ in range(n):
        products = [
            Product("Кофе", 350.0, Address("Москва", "Тверская", "7"))
            for _ in range(3)
        ]
        users.append(
            User("Анна", "anna@mail.ru", Address("Ставрополь", "Ленина", "1"),
                 products=products)
        )
    return users


def measure(users: list, runs: int) -> list[float]:
    """Возвращает время сериализации (секунды) для каждого прогона."""
    # прогрев, результат не учитываем
    for i in range(WARMUP):
        to_dict(users[i % len(users)])

    times = []
    for _ in range(runs):
        start = time.perf_counter()
        for user in users:
            to_dict(user)
        times.append(time.perf_counter() - start)
    return times


if __name__ == "__main__":
    users = build_users(N_OBJECTS)
    times = measure(users, N_RUNS)
    for i, t in enumerate(times, start=1):
        print(f"прогон {i}: {t:.4f} с ({t / len(users) * 1_000_000:.1f} мкс/объект)")
    avg = sum(times) / len(times)
    print(f"среднее: {avg:.4f} с ({avg / len(users) * 1_000_000:.1f} мкс/объект)")

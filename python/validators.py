"""Валидатор объектов по аннотациям типов."""

from typing import Any, get_args, get_origin, get_type_hints


class ValidationError(Exception):
    """Исключение валидации.

    field: имя поля, не прошедшего проверку (или "" для общей ошибки);
    message: описание проблемы.
    """

    def __init__(self, field: str, message: str) -> None:
        self.field = field
        self.message = message
        super().__init__(f"{field}: {message}" if field else message)


def _check_value(value: Any, expected: Any, label: str, errors: list[str]) -> None:
    """Проверяет одно значение и добавляет ошибки в список errors."""
    # list[X]: проверяем сам список и каждый элемент
    if get_origin(expected) is list:
        if not isinstance(value, list):
            errors.append(f"{label}: ожидался list, получен {type(value).__name__}")
            return
        args = get_args(expected)
        if args:
            for i, item in enumerate(value):
                _check_value(item, args[0], f"{label}[{i}]", errors)
        return

    # типы вроде Optional, Any и т.п. не проверяем
    if not isinstance(expected, type):
        return

    # bool - подкласс int, поэтому проверяем отдельно
    if expected is int and type(value) is bool:
        errors.append(f"{label}: ожидался int, получен bool")
        return

    if not isinstance(value, expected):
        errors.append(
            f"{label}: ожидался {expected.__name__}, получен {type(value).__name__}"
        )
        return

    # вложенный объект класса домена - проверяем рекурсивно
    if hasattr(value, "__dict__"):
        errors.extend(validate(value))


def validate(obj: Any) -> list[str]:
    """Проверяет атрибуты объекта на соответствие аннотациям типов.

    Возвращает список ошибок вида "Класс.поле: ожидался X, получен Y".
    Пустой список - объект валиден.
    """
    cls = type(obj)
    hints = get_type_hints(cls)
    errors: list[str] = []

    for name, expected in hints.items():
        label = f"{cls.__name__}.{name}"
        if not hasattr(obj, name):
            errors.append(f"{label}: отсутствует обязательное поле")
            continue
        _check_value(getattr(obj, name), expected, label, errors)

    return errors


def validate_or_raise(obj: Any) -> None:
    """Выбрасывает ValidationError, если validate(obj) вернул ошибки."""
    errors = validate(obj)
    if errors:
        raise ValidationError("", "; ".join(errors))

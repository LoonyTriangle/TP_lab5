"""Сериализация объектов в словарь и обратно (через рефлексию)."""

import datetime
from typing import Any, get_args, get_origin, get_type_hints

# Поля, которые не попадают в результат
SKIP_FIELDS: set[str] = {"password"}


def to_dict(obj: Any) -> Any:
    """Рекурсивно превращает объект в структуру из примитивов, списков и словарей.

    Объект произвольного класса превращается в словарь
    {"__class__": "<имя класса>", "<атрибут>": <значение>, ...}.
    Атрибуты с "_" в начале и поля из SKIP_FIELDS пропускаются.
    Циклические ссылки заменяются строкой "<circular: ИмяКласса>".

    Raises:
        TypeError: если тип объекта не поддерживается.
    """
    return _to_dict(obj, set())


def _to_dict(obj: Any, seen: set[int]) -> Any:
    """Сама сериализация. seen - id объектов текущей ветки рекурсии."""
    # примитивы возвращаем как есть
    if obj is None or isinstance(obj, (int, float, str, bool)):
        return obj

    # datetime и date -> строка ISO
    if isinstance(obj, (datetime.datetime, datetime.date)):
        return obj.isoformat()

    # остальное - коллекции и обычные объекты
    is_collection = isinstance(obj, (list, tuple, set, dict))
    if not is_collection and not hasattr(obj, "__dict__"):
        raise TypeError(f"to_dict: тип {type(obj).__name__} не поддерживается")

    # защита от циклов: этот объект уже обрабатывается выше по цепочке
    if id(obj) in seen:
        return f"<circular: {type(obj).__name__}>"
    seen.add(id(obj))

    try:
        if isinstance(obj, (list, tuple, set)):
            return [_to_dict(item, seen) for item in obj]

        if isinstance(obj, dict):
            return {key: _to_dict(value, seen) for key, value in obj.items()}

        # обычный объект: берем атрибуты экземпляра
        result = {"__class__": obj.__class__.__name__}
        for name, value in vars(obj).items():
            if name.startswith("_") or name in SKIP_FIELDS:
                continue
            result[name] = _to_dict(value, seen)
        return result
    finally:
        # выходим из ветки - объект можно снова встретить в другом месте
        seen.discard(id(obj))


def _convert(expected_type: Any, value: Any, field_name: str) -> Any:
    """Приводит значение из словаря к ожидаемому типу поля."""
    # datetime хранится строкой
    if expected_type is datetime.datetime:
        if not isinstance(value, str):
            raise TypeError(f"{field_name}: ожидалась строка с датой, получен {type(value).__name__}")
        return datetime.datetime.fromisoformat(value)

    # list[X]
    if get_origin(expected_type) is list:
        if not isinstance(value, list):
            raise TypeError(f"{field_name}: ожидался list, получен {type(value).__name__}")
        args = get_args(expected_type)
        if not args:
            return list(value)
        return [_convert(args[0], item, field_name) for item in value]

    # примитивы
    if expected_type in (int, float, str, bool):
        if not isinstance(value, expected_type):
            raise TypeError(
                f"{field_name}: ожидался {expected_type.__name__}, "
                f"получен {type(value).__name__}"
            )
        return value

    # класс домена (вложенный объект)
    if isinstance(expected_type, type):
        if not isinstance(value, dict):
            raise TypeError(f"{field_name}: ожидался dict, получен {type(value).__name__}")
        return from_dict(expected_type, value)

    # остальное оставляем как есть
    return value


def from_dict(cls: type, data: dict[str, Any]) -> Any:
    """Восстанавливает объект класса cls из словаря, полученного из to_dict.

    Лишние ключи (например "__class__") игнорируются.

    Raises:
        KeyError: если в data нет поля класса.
        TypeError: если значение поля не подходит по типу.
    """
    hints = get_type_hints(cls)
    obj = cls.__new__(cls)

    for name, expected_type in hints.items():
        if name not in data:
            raise KeyError(f"{cls.__name__}: нет обязательного поля {name}")
        setattr(obj, name, _convert(expected_type, data[name], name))

    return obj

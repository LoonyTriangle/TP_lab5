"""Реестр сериализуемых классов и метакласс SerializableMeta."""

from python.serializers import to_dict as serialize

# Глобальный реестр: имя класса -> класс
REGISTRY: dict[str, type] = {}


class SerializableMeta(type):
    """Метакласс: регистрирует классы в REGISTRY и добавляет метод to_dict."""

    def __new__(mcs, name: str, bases: tuple, namespace: dict, **kwargs):
        # если у класса нет своего to_dict - добавляем в namespace до создания класса
        if "to_dict" not in namespace:
            def to_dict(self):
                return serialize(self)
            namespace["to_dict"] = to_dict

        cls = super().__new__(mcs, name, bases, namespace, **kwargs)

        # при повторной регистрации с тем же именем старый класс перезаписывается
        REGISTRY[name] = cls
        return cls


def get_class(name: str) -> type:
    """Возвращает класс из реестра по имени.

    Raises:
        KeyError: если класс не зарегистрирован.
    """
    if name not in REGISTRY:
        raise KeyError(f"Класс {name} не зарегистрирован")
    return REGISTRY[name]


def registered_classes() -> dict[str, type]:
    """Возвращает копию реестра."""
    return dict(REGISTRY)


class Serializable:
    """Тот же функционал через __init_subclass__ (для сравнения с метаклассом)."""

    def __init_subclass__(cls, **kwargs):
        super().__init_subclass__(**kwargs)

        if "to_dict" not in cls.__dict__:
            def to_dict(self):
                return serialize(self)
            cls.to_dict = to_dict

        REGISTRY[cls.__name__] = cls


# Демонстрационные классы
class ProductV2(metaclass=SerializableMeta):
    def __init__(self, name: str, price: float) -> None:
        self.name = name
        self.price = price


class ProductV3(Serializable):
    def __init__(self, name: str, price: float) -> None:
        self.name = name
        self.price = price

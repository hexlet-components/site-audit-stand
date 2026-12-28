<div align="center">

<a href="https://hexlet.io/?utm_source=github&utm_medium=link&utm_campaign=site-audit-stand">
    <picture>
        <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/Hexlet/brand-assets/master/images/svg/hexlet_wordmark_white_rus.svg">
        <img src="https://raw.githubusercontent.com/Hexlet/brand-assets/master/images/svg/hexlet_wordmark_primary_rus.svg" alt="Хекслет" height="64">
    </picture>
</a>

# Стенд для аудита сайтов

[![CI](https://github.com/hexlet-components/site-audit-stand/actions/workflows/main.yml/badge.svg)](https://github.com/hexlet-components/site-audit-stand/actions/workflows/main.yml)
[![Check](https://github.com/hexlet-components/site-audit-stand/actions/workflows/check.yml/badge.svg)](https://github.com/hexlet-components/site-audit-stand/actions/workflows/check.yml)

</div>

Компонент создаёт и поддерживает команда [Хекслета](https://hexlet.io/?utm_source=github&utm_medium=link&utm_campaign=site-audit-stand), образовательного проекта.

Это учебный магазин с картой сайта, часть страниц которого сломана намеренно. На нём проверяют программы аудита, в том числе без интернета. Первым стенд использует проект «Аудит доставки страниц» на Go, его шаги и автопроверка опираются на точные ответы сайта.

Версия `1` магазина открыта на <https://site-audit.hexlet.app>. Остальные сайты доступны только при запуске у себя.

## Запуск

```sh
docker run --rm -p 8090-8095:8090-8095 ghcr.io/hexlet-components/site-audit-stand:1
```

Откройте <http://localhost:8090>. Главная страница показывает версию и ожидаемый результат для каждого адреса.

## Сайты

На каждом порту работает отдельный сайт.

| Порт | Что проверяет |
| --- | --- |
| 8090 | магазин со всеми видами находок, недоступными страницами, повтором и чужим адресом в карте |
| 8091 | 40 страниц, которые отвечают с задержкой от 35 мс до 1,4 с |
| 8092 | повреждённая карта сайта |
| 8093 | пустая карта сайта |
| 8094 | карта на 501 страницу |
| 8095 | карты сайта нет |

Порт магазина меняет переменная `PORT`. Адреса в карте строятся по имени из запроса. За прокси с HTTPS передайте заголовок `X-Forwarded-Proto: https`.

## Версии

Номер версии это тег образа. Выпущенный тег не меняется, любая правка ответов выходит следующим номером.

| Тег | Что внутри |
| --- | --- |
| `1` | магазин до релиза |
| `2` | тот же магазин после релиза, для проектов, которые сравнивают два аудита |

Во второй версии исправлены `/about`, `/limited` и цепочка `/promo`, от неё остался один редирект. Сломались `/catalog`, `/contacts`, `/etag` и `/logo.png`. Появились `/sale` и `/delivery`, а `/old-catalog` пропала из карты. Остальные страницы отвечают как прежде.

## Разработка

```sh
mise run setup
mise run start
mise run test
mise run check
```

После правки `web/input.css` соберите стили командой `mise run css`.

Чтобы выпустить версию, поменяйте `version` в `main.go`, отправьте коммит в `main` и поставьте на него git-тег с тем же номером. Образ для amd64 и arm64 соберёт и опубликует GitHub Actions.

# GoOrb Companion

[Скачать Campaign.exe для Windows x64](https://github.com/ward-sentry/GoOrbCompanion/releases/latest/download/Campaign.exe) · [Все релизы](https://github.com/ward-sentry/GoOrbCompanion/releases)

![Лента заданий второго акта](docs/ribbon.png)

Оверлей для кампании Path of Exile 2 под Windows x64. Работает отдельно от GoOrb. Подсказки основаны на [гайде Domistae](https://domistae.github.io/poe2-leveling/).

## Использование

Сохраните Campaign.exe в папке с правом записи и запустите программу. При первом запуске откроется окно выбора файла. Изменить путь можно через «Настройки» в трее. Укажите файл `logs\Client.txt` из папки игры. Для разового запуска с другим путём используйте `Campaign.exe -log "D:\Games\Path of Exile 2\logs\Client.txt"`.

При активном окне игры лента показывает задания текущего акта. В центре находится цель, слева пройденные этапы, справа следующие. Знак ≈ означает предположительную победу. Alt + щелчок по карточке меняет отметку. Через трей можно выбрать героя, просмотреть все акты и закрыть программу.

Программа читает локальный лог за текущий месяц. Не все награды видны в логе. Ручные отметки хранятся в campaign.json, путь к логу в campaign-log.txt рядом с программой. Лог и прогресс остаются на компьютере.

## Обновление

В меню значка в трее выберите «Проверить обновления». Компаньон запросит последний стабильный релиз на GitHub. После подтверждения он скачает Campaign.exe, проверит размер и SHA-256 по данным GitHub и перезапустится. Если новая версия не запустится, программа попытается восстановить предыдущую сборку. При ручном обновлении закройте компаньон и замените только Campaign.exe.

## Сборка

В PowerShell из корня репозитория с Go 1.27.5 или новее выполните

```powershell
go test ./...
go build -ldflags "-H windowsgui" -o Campaign.exe .
```

Значок и метаданные включены в файл ресурсов Windows. После изменения assets/winres.json выполните из internal/desktop

```powershell
go run github.com/tc-hib/go-winres@v0.3.3 make --in assets/winres.json --arch amd64 --out icon --file-version 1.0.1 --product-version 1.0.1
```

[MIT](LICENSE) · [Montserrat OFL](internal/desktop/assets/montserrat/OFL.txt) · [Go](internal/desktop/assets/Go-LICENSE.txt)

This product isn't affiliated with or endorsed by Grinding Gear Games in any way.

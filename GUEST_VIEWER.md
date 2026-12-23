# Guest Viewer Fork (`custom/guest-viewer`)

Коротка пам'ятка по змінах у цьому форку PhotoPrism CE (база: `0b3d1d45a` / `origin/release`, LXC: Debian 13 `trixie`, `x86_64`).

## Що змінено

Існуючі файли PhotoPrism **не редагувались** — уся логіка винесена в нові файли, щоб уникати конфліктів при `rebase`:

- `internal/auth/acl/rules_guest_viewer.go` — у `init()` надає ролі `guest` read-only доступ до не-приватної бібліотеки:
  - **З реакціями** (`AccessLibrary`, `AccessShared`, `ActionSearch`, `ActionView`, `ActionDownload`, `ActionReact`): `photos`, `videos`, `albums`, `places`.
  - **Лише перегляд** (`AccessLibrary`, `AccessShared`, `ActionSearch`, `ActionView`, `ActionDownload`): `folders`, `moments`, `calendar`, `labels`, `people`, `favorites`.
- `internal/auth/acl/rules_guest_viewer_test.go` — unit-тест для перевірки виданих і заборонених прав.
- `.github/workflows/build-guest-viewer.yml` — збірка бінарника в `photoprism/develop:trixie` (`linux/amd64`) з прогоном `go test -v ./internal/auth/acl/...`.

## Що залишається заблокованим для `guest`

- Приватні фото/альбоми/люди та NSFW-мітки (`AccessPrivate` не видається).
- Редагування, видалення, архів, завантаження, шаринг, адміністрування (`ActionUpdate`, `ActionDelete`, `ActionCreate`, `ActionUpload`, `ActionShare`, `ActionManage`, `FullAccess`).
- Прямий лістинг директорій `/api/v1/folders/*` (`ResourceFiles` не отримує `AccessAll`).
- `GrantDefaults` клонується перед зміною, тому `visitor` та інші ролі не зачеплені.

## Збірка через GitHub Actions

1. Вкладка **Actions** у форку → `Build PhotoPrism (Guest Viewer, Debian trixie amd64)`.
2. Запускається автоматично на `push` у `custom/guest-viewer` або вручну через **Run workflow**.
3. Готовий артефакт: `photoprism-guest-viewer-trixie-amd64` (містить `photoprism` та `photoprism.sha256`).

## Оновлення бінарника в Proxmox LXC

> Перед заміною обов'язково зробіть **Snapshot LXC** у Proxmox. Збірка базується на **CE** (без Plus-оверлеїв), але сумісна з тією самою БД і фото.

```bash
cp /opt/photoprism/bin/photoprism /opt/photoprism/bin/photoprism.bak
systemctl stop photoprism
cp /tmp/photoprism /opt/photoprism/bin/photoprism
chmod 755 /opt/photoprism/bin/photoprism
/opt/photoprism/bin/photoprism version
systemctl start photoprism
systemctl status photoprism
```

Відкат: повернути `/opt/photoprism/bin/photoprism.bak` або відкотити Snapshot.

## Оновлення після нового релізу PhotoPrism

```powershell
git fetch origin
git checkout custom/guest-viewer
git rebase origin/release
git push --force-with-lease myfork custom/guest-viewer
```

Після цього в LXC: Snapshot → `update` → перевірити `/opt/photoprism/bin/photoprism version` та `libonnxruntime` → замінити `bin/photoprism` на свіжий артефакт із GitHub Actions.

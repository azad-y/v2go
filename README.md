[![GPLv3 license](https://img.shields.io/badge/License-GPLv3-blue.svg)](https://www.gnu.org/licenses/gpl-3.0.html) [![Update Configs](https://github.com/azad-y/v2go/actions/workflows/update-configs.yml/badge.svg)](https://github.com/azad-y/v2go/actions/workflows/update-configs.yml) ![Go Version](https://img.shields.io/badge/Go-1.26+-blue.svg) ![GitHub Stars](https://img.shields.io/github/stars/azad-y/v2go?style=flat&logo=github&color=yellow) ![Last Commit](https://img.shields.io/github/last-commit/azad-y/v2go?style=flat&logo=github&color=green)

<div dir="rtl">

# v2go — جمع‌آوری و تست زندهٔ کانفیگ‌ها

v2go کانفیگ‌ها را از منابع عمومی جمع می‌کند، هر کدام را با عبور دادن ترافیک واقعی از هستهٔ داخلی Xray آزمایش می‌کند و فقط کانفیگ‌های سالم را به‌صورت لینک اشتراک منتشر می‌کند.

## لینک اشتراک

لینک اصلی (پیشنهادی، حداکثر ۱۰۰ کانفیگ):

<div dir="ltr">

```
https://raw.githubusercontent.com/azad-y/v2go/main/AllConfigsSub.txt
```

</div>

بر اساس پروتکل:

<div dir="ltr">

```
https://raw.githubusercontent.com/azad-y/v2go/main/Splitted-By-Protocol/vless.txt
https://raw.githubusercontent.com/azad-y/v2go/main/Splitted-By-Protocol/wireguard.txt
https://raw.githubusercontent.com/azad-y/v2go/main/Splitted-By-Protocol/ss.txt
https://raw.githubusercontent.com/azad-y/v2go/main/Splitted-By-Protocol/trojan.txt
https://raw.githubusercontent.com/azad-y/v2go/main/Splitted-By-Protocol/hy2.txt
https://raw.githubusercontent.com/azad-y/v2go/main/Splitted-By-Protocol/cloudflare.txt
```

</div>

بر اساس کشور (به‌جای `XX` کد دوحرفی کشور را بگذارید، مثل `US` یا `DE`):

<div dir="ltr">

```
https://raw.githubusercontent.com/azad-y/v2go/main/Splitted-By-Country/XX.txt
```

</div>

فایل کشور فقط وقتی وجود دارد که در آخرین اجرا کانفیگی از آن کشور منتشر شده باشد.

### روش استفاده

1. یکی از لینک‌های بالا را کپی کنید.
2. در بخش اشتراک (Subscription) برنامهٔ خود آن را اضافه کنید.
3. اشتراک را مرتب به‌روزرسانی کنید. فهرست‌ها روزی یک بار تازه می‌شوند.

### برنامه‌های سازگار

| سیستم | برنامه |
|---|---|
| اندروید | v2rayNG، Hiddify |
| iOS | Streisand، Shadowrocket |
| ویندوز و لینوکس | Hiddify، v2rayN، Nekoray |
| macOS | V2rayU |

پشتیبانی از Hysteria2 و WireGuard در همهٔ برنامه‌ها یکسان نیست.

## روش کار

1. **دریافت:** بیش از ۳۰ منبع عمومی هم‌زمان دانلود می‌شوند.
2. **غربال:** سرورهای غیرقابل‌دسترس با تست TCP کنار می‌روند (Hysteria2 و WireGuard روی UDP هستند و این مرحله را ندارند). پارامترهای خراب رد می‌شوند و تکراری‌ها بر اساس پروتکل، مشخصات کاربر، آدرس و پورت حذف می‌شوند.
3. **تست زنده (Real delay):** هر کانفیگ در Xray-core داخل حافظه اجرا می‌شود و یک درخواست واقعی از آن عبور می‌کند.
4. **تست عمیق:** بهترین‌ها (دو برابر سهم هر پروتکل) حدود ۳۰ ثانیه دوباره آزمایش می‌شوند: هر ۳ ثانیه یک پینگ، و سه دانلود یک مگابایتی. کانفیگی که بیش از ۳۰٪ پینگ‌ها را از دست بدهد حذف می‌شود.
5. **امتیازدهی:** بر اساس قطعی، پینگ، نوسان پینگ، سرعت دانلود، نوسان سرعت و سابقهٔ سالم بودن در اجراهای قبلی (`history.json`).
6. **انتشار:** حداکثر ۱۰۰ کانفیگ، به ترتیب امتیاز، با نامی مثل `🇺🇸 v2go | US | VLESS | 1`. کشور بر اساس آدرس خروجی واقعی تعیین می‌شود.

اندازه‌گیری‌های هر اجرا در [TEST_REPORT.md](TEST_REPORT.md) است.

### سهم هر پروتکل

| پروتکل | سهم |
|---|---|
| VLESS | ۴۰٪ |
| WireGuard (WARP) | ۲۵٪ |
| Shadowsocks | ۱۵٪ |
| Trojan | ۱۰٪ |
| Hysteria2 | ۱۰٪ |

اگر پروتکلی کانفیگ سالم کافی نداشته باشد، جای خالی اول به VLESS می‌رسد. VMess، SSR و TUIC تست و منتشر نمی‌شوند.

> **توجه:** همهٔ تست‌ها از دستگاهی انجام می‌شود که برنامه روی آن اجرا شده (در حالت خودکار، سرور GitHub). نتیجه روی اینترنت شما می‌تواند متفاوت باشد.

### زمان‌بندی

برنامه با GitHub Actions روزی یک بار (ساعت ۰۰:۰۰ UTC)، با هر push به `main` و به‌صورت دستی اجرا می‌شود. GitHub گاهی اجرای زمان‌بندی‌شده را با تأخیر انجام می‌دهد.

## اجرا روی دستگاه خودتان

پیش‌نیازها: Go نسخهٔ 1.26 یا بالاتر، و Git.

<div dir="ltr">

```bash
git clone --depth=1 https://github.com/azad-y/v2go.git
cd v2go
go build -o aggregator .
ulimit -n 65535
./aggregator
```

</div>

پایگاه دادهٔ GeoIP در صورت نبود، خودکار دانلود می‌شود.

### تست فهرست خودتان

برای آزمایش از شبکهٔ خودتان، فایلی شامل لینک‌ها (هر خط یک لینک، یا اشتراک base64) بدهید:

<div dir="ltr">

```bash
./aggregator -input my-configs.txt
```

</div>

کانفیگ‌های سالم تست اول همان لحظه در `working-live.txt` نوشته می‌شوند. این دستور فایل‌های خروجی پوشهٔ جاری را بازنویسی می‌کند.

### تنظیمات

| گزینه | متغیر محیطی | پیش‌فرض | توضیح |
|---|---|---|---|
| `-concurrency` | `V2GO_TEST_CONCURRENCY` | 500 | تعداد تست هم‌زمان. بالاتر از ۵۰۰ نتیجه را بدتر می‌کند. |
| `-timeout` | `V2GO_TEST_TIMEOUT` | 5 | مهلت هر تست به ثانیه |
| `-deep=false` | ندارد | روشن | رد کردن تست عمیق (مصرف اینترنت کمتر) |

### تست‌های کد

<div dir="ltr">

```bash
go test ./...
```

</div>

در بخش Actions با اجرای دستی workflow به نام Test، کل برنامه آزمایشی اجرا می‌شود و چیزی commit نمی‌شود.

## فایل‌های خروجی

<div dir="ltr">

```
AllConfigsSub.txt        همهٔ کانفیگ‌های منتشرشده (متن ساده)
Sub1.txt                 همان فهرست با سرتیتر جداگانه
Base64/                  نسخهٔ base64 فایل‌های Sub
Splitted-By-Protocol/    به تفکیک پروتکل (base64)
Splitted-By-Country/     به تفکیک کشور
TEST_REPORT.md           گزارش تست
history.json             سابقهٔ سالم بودن سرورها
UPDATE_SUMMARY.md        خلاصهٔ آخرین اجرا
```

</div>

## ساختار کد

| بخش | کار |
|---|---|
| `main.go` | اجرای مراحل: دریافت، غربال، حذف تکراری، نام‌گذاری و خروجی |
| `internal/converter` | تبدیل لینک‌ها به تنظیمات Xray |
| `internal/tester` | تست زنده و تست عمیق |
| `select.go`، `history.go`، `deep.go` | امتیازدهی، سهم‌بندی، سابقه و گزارش |
| `cloudflare.go`، `sort.go` | فایل‌های تفکیکی |
| `.github/workflows/` | تست و انتشار خودکار |

## مشارکت

مشارکت پذیرفته می‌شود. برای تغییرات بزرگ اول یک Issue باز کنید.

## مجوز

این پروژه تحت مجوز GNU GPL نسخهٔ 3.0 است. فایل [LICENSE](LICENSE) را ببینید.

## قدردانی

- [Danialsamadi/v2go](https://github.com/Danialsamadi/v2go) — پروژه‌ای که این مخزن از آن منشعب شده است
- [Epodonios/v2ray-configs](https://github.com/Epodonios/v2ray-configs) — ایده و پیاده‌سازی اولیه
- [XTLS/Xray-core](https://github.com/XTLS/Xray-core) — هستهٔ پروکسی برای تست
- [NiREvil/vless](https://github.com/NiREvil/vless)، [Daey886/warp-nodes](https://github.com/Daey886/warp-nodes)، [SaintBanana/Warp](https://github.com/SaintBanana/Warp) — منابع WireGuard
- جامعهٔ V2Ray برای مستندات پروتکل‌ها

</div>

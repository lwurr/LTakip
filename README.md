# LTakip Yazilimi 1.0

LTakip, Windows icin hazirlanmis sade bir masaustu gelir-gider takip uygulamasidir.

Uygulama ile:

- Gelir kaydi ekleyebilirsiniz.
- Gider kaydi ekleyebilirsiniz.
- Isci maasi kaydi tutabilirsiniz.
- Toplam gelir, toplam gider, toplam maas ve net bakiyeyi gorebilirsiniz.
- Kayitlari `data.json` dosyasinda yerel olarak saklayabilirsiniz.
- JSON import/export yapabilirsiniz.
- Acik/koyu mod arasinda gecis yapabilirsiniz.

## Ekran Ozeti

Ana ekranda dort ozet karti bulunur:

- Toplam Gelir
- Toplam Gider
- Isci Maaslari
- Net Bakiye

Kayit listesinde tum gelir, gider ve maas hareketleri tablo halinde gosterilir.

## Veri Saklama

Veriler exe ile ayni klasorde olusan `data.json` dosyasinda saklanir.

Ornek veri formati:

```json
{
  "records": [
    {
      "type": "income",
      "amount": 1000,
      "description": "Satis",
      "date": "2026-05-01"
    }
  ]
}
```

## Kaynaktan Calistirma

Gereksinimler:

- Go 1.26 veya ustu
- Windows

Calistirma:

```powershell
go run .
```

## Windows EXE Build

Icon ve manifest gomulu build icin:

```powershell
go install github.com/akavel/rsrc@latest
rsrc -manifest app.manifest -ico profil.ico -o rsrc.syso
go build -ldflags="-H=windowsgui" -o LTakip.exe
```

Boyutu kucultulmus build almak isterseniz:

```powershell
go build -ldflags="-s -w -H=windowsgui" -o LTakip.exe
```

## Dosya Yapisi

- `main.go`: uygulama baslangici
- `model.go`: veri modelleri ve toplam hesaplari
- `storage.go`: JSON okuma/yazma islemleri
- `ui.go`: masaustu arayuzu
- `app.manifest`: Windows common-controls manifest dosyasi
- `profil.ico`: uygulama iconu

## Lisans

Bu proje acik kaynak olarak yayinlanmistir.

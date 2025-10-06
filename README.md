# 🎮 Gamegos Backend - Case Study
## LiveOps Events / Join Function
### Author: Burak Can Heyal

Teknolojiler: **Golang + PostgreSQL + GORM + Zap Logging + Docker**

Bu doküman, Gamegos uygulamasının backend mimarisi, API kullanımı ve veri modelini detaylandırmaktadır.

---

## Table of Contents
1. [Project Overview](#project-overview)
2. [Architecture & Flow](#architecture--flow)
3. [API Usage](#api-usage)
4. [Database Design (ERD)](#database-design-erd)
5. [Pseudo-code](#pseudo-code)
6. [Setup / Installation](#setup--installation)
7. [Docs](#docs)
8. [Testing](#testing)

---

## Project Overview

Gamegos, çok oyunculu bir oyun platformudur. Backend tarafı Go ve PostgreSQL kullanılarak geliştirilmiştir. Temel hedefler:

- Oyuncu ve oyun yönetimi
- Kategorilere göre oyuncu listeleri
- Oyuncu durum takibi ve istatistik
- Event-driven microservice mimarisi

### Database Tercihleri: PostgreSQL ve SQLite

#### **Backend’de PostgreSQL kullanmamızın nedeni şu:**

Veri bütünlüğü ve transaction yönetimi kritik, PostgreSQL bunu en üst düzeyde sağlıyor.

JSONB, window functions ve stored procedures gibi özelliklerle karmaşık veri manipülasyonları ve analizleri mümkün oluyor.

Çok oyunculu bir platformda yüksek eşzamanlılık ve hızlı veri erişimi gerekiyor.

Enrollment ve grup yönetimi gibi kritik işlemler güvenle yürütülebiliyor.

#### **Öte yandan, testlerde SQLite in-memory kullanıyoruz:**

Testler hızlı çalışıyor ve gerçek veritabanına dokunulmuyor.

Her test kendi memory DB’sinde çalıştığı için testler bağımsız ve güvenli.

CI/CD veya lokal geliştirme ortamında ek kurulum gerektirmiyor. 

epository yapısını değiştirmeye gerek kalmadan kullanılabiliyor.

---

## Architecture & Flow

**Mimari:**
- Hexagonal / Clean Architecture
- Event-driven communication
- RESTful API endpoint’leri

**Flowchart / Süreç:**
1. Kullanıcı istek gönderir (HTTP/REST)
2. API Gateway isteği alır ve ilgili service’e yönlendirir
3. Service iş mantığını uygular
4. Veritabanı ile etkileşim kurar (CRUD)
5. Event bus üzerinden ilgili event’i publish eder
6. Diğer servisler event’i subscribe ederek gerekli aksiyonu gerçekleştirir

Referans flowchart: [./docs/flowchart.png](./docs/flowchart.png)

---

## API Usage

API detayları ve örnekler için bakınız: [`./docs/api_usage.md`](./docs/api_usage.md)

---

## Database Design ERD

Detaylı ERD için bakınız: [`./docs/erd.png`](./docs/erd.png)
Detaylı ERD dökümanı için bakınız: [`./docs/erd.md`](./docs/erd.md)

---

## Pseudo-code

Detaylı pseudo-code için bakınız: [`./docs/flow.md`](./docs/flow.md)

---

## Setup / Installation

Gamegos backend uygulamasını Docker kullanarak ayağa kaldırmak için aşağıdaki adımları izleyebilirsiniz.


```bash
# 1. Repository’yi klonlayın
git clone https://github.com/burakcanheyal/gamegos_heyal.git
cd gamegos-backend

# 2. Ortam değişkenlerini ayarlayın
# .env.example dosyasını kopyalayıp .env oluşturuyoruz
cp .env.example .env

# Gerekli ortam değişkenlerini örnek olarak aşağıda görebilirsiniz
# DB_URL="host=postgres_db user=postgres password=gamegos12345 dbname=cart port=5432 sslmode=disable"

# 3. Docker Compose ile uygulamayı başlatın
# Bu komut backend ve PostgreSQL servisini ayağa kaldırır
docker-compose up -d --build
#Eğer PostgreSql'den TCP dial error alınırsa servis tekrardan başlatılırsa sorun çözülür

# 4. Container’ları kontrol edin
docker-compose ps  # Çalışan container’ları listeler

# 5. API’ye erişim testi
curl http://localhost:8001/player  # Tüm oyuncuları listeler

# 6. Logları takip etme
docker-compose logs -f  # Container loglarını canlı izler

# 7. Container’ları durdurma ve temizleme
docker-compose down  # Container’ları durdurur ve network’leri temizler
```

--- 

## Testing

Gamegos backend servislerinin doğru çalıştığını doğrulamak için test süreci aşağıdaki gibidir.

### 1. Test Script

Projede, API ve temel iş mantığını test etmek için `test-api.ps1` PowerShell script’i bulunmaktadır. Bu script:

- Tüm oyuncu listelerini çeker
- Tekli oyuncu bilgilerini çeker
- Tüm grup listelerini çeker
- Tekli grup bilgilerini çeker
- Belirli event’lere join fonksiyonunu test eder
- Response ve HTTP status kodlarını doğrular
- Single Join Testi
- Duplicate Requests Tesi
- Concurrent Joins (36 kullanıcı listesi ile aralarında mevcutta katılan oyuncularda var)

### 2. Çalıştırma Adımları

1. PowerShell açın ve proje dizinine gidin:

```powershell
cd path\to\gamegos-backend

.\test-api.ps1
```
### 2. Unit Test
[Enrollment Service Test](./internal/domain/service/enrollment_service_test.go)
Group Creation ve Level ile Category determinasyonunun testleri mevcuttur.
[Group Service Test](./internal/domain/service/group_service_test.go)
Burada enum formatta saklanan Category isimlerinin karşılığını string olarak aldığımız function testi mevcuttur.
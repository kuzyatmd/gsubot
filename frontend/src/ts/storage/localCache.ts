// @/ts/storage/localCache.ts
interface CacheEntry<T> {
  value: T
  expiresAt: number | null // timestamp в мс или null (бессрочно)
}

export class LocalCache {
  private prefix: string

  constructor(prefix = 'gsubot') {
    this.prefix = prefix
  }

  private buildKey(key: string): string {
    return `${this.prefix}:${key}`
  }

  /**
   * Сохраняет данные в localStorage.
   * @param ttlMs Время жизни в миллисекундах (если не передано — хранится бессрочно)
   */
  set<T>(key: string, value: T, ttlMs?: number): void {
    try {
      const entry: CacheEntry<T> = {
        value,
        expiresAt: ttlMs ? Date.now() + ttlMs : null,
      }
      localStorage.setItem(this.buildKey(key), JSON.stringify(entry))
    } catch (err) {
      console.warn(`[LocalCache] Ошибка записи ключа "${key}":`, err)
    }
  }

  /**
   * Читает данные из кэша. Возвращает null, если данных нет или истёк TTL.
   */
  get<T>(key: string): T | null {
    try {
      const raw = localStorage.getItem(this.buildKey(key))
      if (!raw) return null

      const entry: CacheEntry<T> = JSON.parse(raw)
      if (entry.expiresAt !== null && Date.now() > entry.expiresAt) {
        this.remove(key)
        return null
      }

      return entry.value
    } catch {
      this.remove(key)
      return null
    }
  }

  remove(key: string): void {
    localStorage.removeItem(this.buildKey(key))
  }
}

// Единый инстанс кэша для всего приложения
export const appCache = new LocalCache('gsubot')
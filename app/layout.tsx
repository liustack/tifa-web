import { Outlet } from '@tanstack/react-router'
import { TifaError, useLanguage } from 'tifa/client'
import { I18nProvider, i18n, useTranslation } from 'tifa/i18n'
import { RootProvider } from 'fumadocs-ui/provider/tanstack'
import { Link } from '@tanstack/react-router'
import { SiteShell } from '@/components/site-shell'
import { site } from '@/components/site'
import { ThemeProvider, themeScript } from '@/components/theme'
import headingFont from '@fontsource/ibm-plex-sans/files/ibm-plex-sans-latin-600-normal.woff2'
import './styles.css'

// Head tags of every page, also of the 404 page, that do not depend on the language. The title
// and the description are in head below, and a page's head can set its own.
export const documentHead = {
  meta: [
    { property: 'og:site_name', content: `${site.name} by liustack` },
    { property: 'og:type', content: 'website' },
    { property: 'og:image', content: `${site.url}/tifa-og.png` },
    { name: 'twitter:card', content: 'summary_large_image' },
    { name: 'twitter:site', content: '@liustack' },
  ],
  links: [
    // Files in public/, not imports: Vite would inline an icon this small as a data URL, which
    // Google's results and the tools that ask for /favicon.ico cannot use.
    { rel: 'icon', href: '/favicon.ico', sizes: '48x48' },
    { rel: 'icon', href: '/favicon.svg', type: 'image/svg+xml' },
    { rel: 'apple-touch-icon', href: '/apple-touch-icon.png' },
    // The headings' weight arrives before the first paint, so the hero does not move when it
    // loads (it moved the terminal beside the heading by a fifth of the screen).
    { rel: 'preload', href: headingFont, as: 'font', type: 'font/woff2', crossOrigin: 'anonymous' as const },
  ],
  scripts: [{ children: themeScript }],
}

// The title and description of a page that sets none of its own.
export const head = () => {
  const title = `${site.name} | ${i18n.t('hero.tagline')}`
  const description = i18n.t('hero.description')
  return {
    meta: [
      { title },
      { name: 'description', content: description },
      { property: 'og:title', content: title },
      { property: 'og:description', content: description },
    ],
  }
}

function Providers({ children }: { children: React.ReactNode }) {
  const { t } = useTranslation()
  const language = useLanguage()
  // Fumadocs finds its own texts (search, theme, copy buttons) by their English wording. English
  // needs no table.
  const translations = t('fumadocs', { returnObjects: true }) as Record<string, string>
  return (
    // The search address is written out because Fumadocs builds the default from Vite's base,
    // which is /__tifa/vite/ under tifa dev. In Chinese it is the route under /zh-CN, so that
    // search answers in that language.
    <RootProvider
      i18n={{ locale: language, translations }}
      theme={{ enabled: false }}
      search={{ options: { api: language === 'en-US' ? '/api/search' : `/${language}/api/search` } }}
    >
      {children}
    </RootProvider>
  )
}

export default function Root() {
  return (
    <I18nProvider>
      <ThemeProvider>
        <Providers>
          <Outlet />
        </Providers>
      </ThemeProvider>
    </I18nProvider>
  )
}

// Error shows inside this Layout when a page fails to load or render and has no Error of its
// own, and for a URL that matches no page, as a TifaError with status 404.
export function ErrorBoundary({ error }: { error: unknown }) {
  const { t } = useTranslation()
  const notFound = error instanceof TifaError && error.status === 404
  return (
    <SiteShell>
      <main className="mx-auto flex w-full max-w-xl flex-1 flex-col justify-center gap-4 px-4 py-24">
        <h1 className="text-2xl font-semibold">{notFound ? t('error.notFound') : t('error.failed')}</h1>
        <p>
          <Link to="/" className="underline underline-offset-4">
            {t('error.home')}
          </Link>
        </p>
      </main>
    </SiteShell>
  )
}

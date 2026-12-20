import { Link } from '@tanstack/react-router'
import { useLanguage } from 'tifa/client'
import { useTranslation } from 'tifa/i18n'
import { site } from './site'
import { ThemeSwitch } from './theme-switch'

// The docs of the libraries: each address leads to the first doc of its area.
const SQLITE_DOCS = '/liustack-sqlite' as never
const BEASTJS_DOCS = '/beastjs' as never

// SiteFooter is the links at the bottom of every page, with the theme switch at its end.
export function SiteFooter() {
  const { t } = useTranslation()
  const link = 'hover:text-fd-foreground'
  // liustack.dev is in Chinese at / and in English at /en.
  const liustack = useLanguage() === 'zh-CN' ? 'https://liustack.dev' : 'https://liustack.dev/en'
  return (
    <footer className="border-t border-fd-border">
      <div className="mx-auto flex w-full max-w-(--fd-layout-width) flex-wrap items-center gap-x-6 gap-y-3 px-4 py-6 text-sm text-fd-muted-foreground min-[560px]:px-8">
        <Link to={site.links.docs} className={link}>
          {t('nav.docs')}
        </Link>
        <span className="inline-flex items-center gap-3">
          <span>{t('footer.libraries')}</span>
          <Link to={SQLITE_DOCS} className={link}>
            liustack/sqlite
          </Link>
          <Link to={BEASTJS_DOCS} className={link}>
            beastjs
          </Link>
        </span>
        <Link to="/examples" className={link}>
          {t('nav.examples')}
        </Link>
        <Link to="/showcase" className={link}>
          {t('nav.showcase')}
        </Link>
        <Link to="/changelog" className={link}>
          {t('nav.changelog')}
        </Link>
        <Link to="/why" className={link}>
          {t('nav.why')}
        </Link>
        <a href={site.links.github} className={link}>
          GitHub
        </a>
        <a href={site.links.x} className={link}>
          X
        </a>
        <a href={site.links.source} className={link}>
          {t('footer.source')}
        </a>
        <span>{t('footer.license')}</span>
        <span>
          Built with Tifa by{' '}
          <a href={liustack} className={link}>
            liustack
          </a>
        </span>
        <div className="ms-auto">
          <ThemeSwitch />
        </div>
      </div>
    </footer>
  )
}

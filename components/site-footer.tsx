import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useLanguage } from 'tifa/client'
import { useTranslation } from 'tifa/i18n'
import logo from './brand/tifa-logo.svg'
import logoDark from './brand/tifa-logo-dark.svg'
import { site } from './site'
import { ThemeSwitch } from './theme-switch'

// The pages of the libraries whose docs the site serves.
const SQLITE = '/liustack-sqlite' as never
const BEASTJS = '/beastjs' as never

const link = 'text-fd-muted-foreground transition-colors hover:text-fd-foreground'

// SiteFooter is the bottom of every page: the logo and tagline, the links in columns by what they
// lead to, and a last line with the license, the source of the site and the theme switch.
export function SiteFooter() {
  const { t } = useTranslation()
  // liustack.dev is in English at / and in Chinese at /zh-CN.
  const liustack = useLanguage() === 'zh-CN' ? 'https://liustack.dev/zh-CN' : 'https://liustack.dev'
  return (
    <footer className="border-t border-fd-border text-sm">
      <div className="mx-auto grid w-full max-w-(--fd-layout-width) grid-cols-2 gap-x-8 gap-y-10 px-4 py-12 min-[560px]:grid-cols-3 min-[560px]:px-8 lg:grid-cols-[2fr_1fr_1fr_1fr]">
        <div className="col-span-2 min-[560px]:col-span-3 lg:col-span-1">
          <Link to="/" className="inline-flex items-center" aria-label={site.name}>
            <img src={logo} alt="" height={24} className="h-6 w-auto dark:hidden" />
            <img src={logoDark} alt="" height={24} className="hidden h-6 w-auto dark:block" />
          </Link>
          <p className="mt-3 max-w-xs text-fd-muted-foreground">{t('hero.tagline')}</p>
        </div>
        <Column title={t('footer.framework')}>
          <Link to={site.links.docs} className={link}>
            {t('nav.docs')}
          </Link>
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
        </Column>
        <Column title={t('footer.libraries')}>
          <Link to={SQLITE} className={link}>
            liustack/sqlite
          </Link>
          <Link to={BEASTJS} className={link}>
            beastjs
          </Link>
        </Column>
        <Column title={t('footer.community')}>
          <a href={site.links.github} className={link}>
            GitHub
          </a>
          <a href={site.links.x} className={link}>
            X
          </a>
        </Column>
      </div>
      <div className="border-t border-fd-border">
        <div className="mx-auto flex w-full max-w-(--fd-layout-width) flex-wrap items-center gap-x-6 gap-y-3 px-4 py-5 text-fd-muted-foreground min-[560px]:px-8">
          <span>{t('footer.license')}</span>
          <a href={site.links.source} className={link}>
            {t('footer.source')}
          </a>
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
      </div>
    </footer>
  )
}

function Column({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div>
      <h2 className="font-medium text-fd-foreground">{title}</h2>
      <div className="mt-3 flex flex-col items-start gap-2">{children}</div>
    </div>
  )
}

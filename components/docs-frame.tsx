import type { ComponentProps } from 'react'
import { Outlet } from '@tanstack/react-router'
import { DocsLayout } from 'fumadocs-ui/layouts/docs'
import { Container } from 'fumadocs-ui/layouts/docs/slots/container'
import { SidebarTrigger } from 'fumadocs-ui/components/sidebar/base'
import { useTranslation } from 'tifa/i18n'
import { GitHubIcon, MenuIcon } from '@/components/icons'
import { SiteFooter } from '@/components/site-footer'
import { Nav, SiteHeader, menuLink } from '@/components/site-header'

// What the Layout of a docs area gives: the tree of the sidebar, and for the docs of a library
// its name, its version and its repository on GitHub.
export type DocsFrameData = {
  tree: unknown
  name: string
  version: string
  repo: string
  library: boolean
}

// The header is the header of every page of the site, above the grid of the docs, so that the
// sidebar and the table of contents start below it (--fd-banner-height). On a narrow screen its
// menu button opens the sidebar, which holds the links of the site above the tree of the docs.
function DocsContainer(props: ComponentProps<'div'>) {
  const { t } = useTranslation()
  return (
    <>
      <SiteHeader
        menu={
          <SidebarTrigger
            aria-label={t('nav.menu')}
            className="inline-flex size-9 items-center justify-center rounded-md text-fd-muted-foreground transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground"
          >
            <MenuIcon />
          </SidebarTrigger>
        }
      />
      <Container {...props} style={{ ...props.style, ['--fd-banner-height' as string]: '4rem' }} />
    </>
  )
}

// The sidebar has no logo, search or collapse button of its own, since the header has them.
const none = () => null

// DocsFrame is the sidebar and the footer around the docs of one area: Tifa's, or a library's.
export function DocsFrame({ data }: { data: DocsFrameData }) {
  const { tree, name, version, repo, library } = data
  const { t } = useTranslation()
  return (
    <>
      <DocsLayout
        tree={tree as never}
        nav={{ enabled: false }}
        tabs={false}
        slots={{ container: DocsContainer, navTitle: none, searchTrigger: false, themeSwitch: false, languageSelect: false }}
        sidebar={{
          collapsible: false,
          banner: (
            <>
              <Nav className="flex flex-col gap-1 border-b border-fd-border pb-3 md:hidden" linkClass={menuLink} />
              {library ? (
                <div className="flex flex-col gap-1 px-2">
                  <a href={repo} className="inline-flex items-center gap-2 text-sm font-medium text-fd-foreground hover:underline">
                    <GitHubIcon />
                    {name}
                  </a>
                  <p className="text-xs text-fd-muted-foreground">{t('docs.libraryVersion', { version })}</p>
                </div>
              ) : (
                <p className="px-2 text-xs text-fd-muted-foreground">{t('docs.version', { version })}</p>
              )}
            </>
          ),
        }}
      >
        <Outlet />
      </DocsLayout>
      <SiteFooter />
    </>
  )
}

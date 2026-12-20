import { Link } from '@tanstack/react-router'
import type { HTMLProps } from 'tifa/client'
import { useTranslation } from 'tifa/i18n'
import { GitHubIcon } from './icons'
import { Prose, ProseTitle, proseHead } from './prose'
import { SiteShell } from './site-shell'

type Library = { title: string; description: string; body: HTMLProps['value']; docs: string; repo: string }

// LibraryPage is the page of a library whose docs the site serves: its title, the way into its
// docs and its repository, and its text from content/pages.
export function LibraryPage({ title, body, docs, repo }: Library) {
  const { t } = useTranslation()
  return (
    <SiteShell>
      <main className="mx-auto w-full max-w-4xl flex-1 px-4 pb-24 pt-12 sm:pt-16 min-[560px]:px-8">
        <ProseTitle>{title}</ProseTitle>
        <div className="-mt-2 mb-10 flex flex-wrap gap-3">
          <Link
            to={docs as never}
            className="inline-flex h-10 items-center rounded-lg bg-fd-primary px-5 text-sm font-medium text-fd-primary-foreground transition-opacity hover:opacity-90"
          >
            {t('library.docs')}
          </Link>
          <a
            href={repo}
            className="inline-flex h-10 items-center gap-2 rounded-lg border border-fd-border px-5 text-sm font-medium transition-colors hover:bg-fd-accent"
          >
            <GitHubIcon width={16} height={16} />
            GitHub
          </a>
        </div>
        <Prose body={body} />
      </main>
    </SiteShell>
  )
}

export const libraryHead = ({ loaderData }: { loaderData?: { title: string; description: string } }) => proseHead(loaderData)

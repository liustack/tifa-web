import { useEffect, useState } from 'react'
import { HTML } from 'tifa/client'
import { i18n, useTranslation } from 'tifa/i18n'
import { DocsBody, DocsDescription, DocsPage, DocsTitle, MarkdownCopyButton, ViewOptionsPopover } from 'fumadocs-ui/layouts/docs/page'
import { site } from '@/components/site'

// What the Load of a docs page gives.
export type DocPageData = {
  title: string
  description: string
  body: string
  headings: { depth: number; text: string; id: string }[]
  markdown: string
  source: string
  site: string
}

// The page actions of Fumadocs put the base of the build (/__tifa/vite/ under tifa dev) before a
// path that starts with /, and leave an address with a scheme alone. So they get the address in
// full: the site's own at first, which is what the server renders, and the origin the browser
// is on once the page is there.
function useOrigin() {
  const [origin, setOrigin] = useState(site.url)
  useEffect(() => setOrigin(window.location.origin), [])
  return origin
}

// DocPage is one doc of any docs area.
export function DocPage({ data }: { data: DocPageData }) {
  const { title, description, body, headings, markdown, source } = data
  const { t } = useTranslation()
  const origin = useOrigin()
  const toc = headings
    .filter((h) => h.depth >= 2 && h.depth <= 3)
    .map((h) => ({ title: h.text, url: `#${h.id}`, depth: h.depth }))
  return (
    <DocsPage toc={toc}>
      <DocsTitle>{title}</DocsTitle>
      <DocsDescription>{description}</DocsDescription>
      <div className="mb-8 flex flex-row flex-wrap items-center gap-2 border-b border-fd-border pb-6">
        <MarkdownCopyButton markdownUrl={origin + markdown}>{t('docs.copyPage')}</MarkdownCopyButton>
        <ViewOptionsPopover markdownUrl={origin + markdown} githubUrl={source} />
      </div>
      <DocsBody>
        <HTML value={body as never} />
      </DocsBody>
    </DocsPage>
  )
}

// docHead is the head of a docs page: its title and description, and the name of its area
// unless the title starts with it.
export const docHead = ({ loaderData }: { loaderData?: { title: string; description: string; site: string } }) => {
  const page = loaderData?.title ?? i18n.t('nav.docs')
  const site = loaderData?.site ?? 'Tifa'
  // The first doc of an area is titled after it, as Tifa docs: the name is not repeated.
  const title = page.startsWith(site) ? page : `${page} | ${site}`
  return {
    meta: [
      { title },
      { name: 'description', content: loaderData?.description },
      { property: 'og:title', content: title },
      { property: 'og:description', content: loaderData?.description },
    ],
  }
}

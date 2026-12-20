import { useLanguage } from 'tifa/client'
import { useTranslation } from 'tifa/i18n'
import { Prose, ProseTitle, proseHead } from '@/components/prose'
import { SiteShell } from '@/components/site-shell'
import { page } from './route.gen'
import tifagoEn from './tifago-en.webp'
import tifagoZh from './tifago-zh.webp'
import liustackEn from './liustack-en.webp'
import liustackZh from './liustack-zh.webp'
import deskdeerEn from './deskdeer-en.webp'
import deskdeerZh from './deskdeer-zh.webp'
import swanslidesEn from './swanslides-en.webp'
import swanslidesZh from './swanslides-zh.webp'

// The sites, each with its home page in both languages and the screenshot of each (1440 x 900,
// shown at 1200 x 750). Each says what the product is, in the words of its own site.
const sites = [
  {
    id: 'tifago',
    name: 'tifago.com',
    en: { href: 'https://tifago.com', shot: tifagoEn },
    zh: { href: 'https://tifago.com/zh-CN', shot: tifagoZh },
  },
  {
    id: 'liustack',
    name: 'liustack.dev',
    en: { href: 'https://liustack.dev', shot: liustackEn },
    zh: { href: 'https://liustack.dev/zh-CN', shot: liustackZh },
  },
  {
    id: 'deskdeer',
    name: 'DeskDeer',
    en: { href: 'https://deskdeer.com', shot: deskdeerEn },
    zh: { href: 'https://deskdeer.com/zh', shot: deskdeerZh },
  },
  {
    id: 'swanslides',
    name: 'Swan Slides',
    en: { href: 'https://swanslides.com', shot: swanslidesEn },
    zh: { href: 'https://swanslides.com/zh', shot: swanslidesZh },
  },
] as const

export default function ShowcasePage() {
  const { title, body } = page.useLoaderData()
  const { t } = useTranslation()
  const zh = useLanguage() === 'zh-CN'
  return (
    <SiteShell>
      <main className="mx-auto w-full max-w-6xl flex-1 px-4 pb-24 pt-12 sm:pt-16 min-[560px]:px-8">
        <ProseTitle>{title}</ProseTitle>
        <div className="max-w-3xl">
          <Prose body={body} />
        </div>
        <ul className="mt-10 grid gap-x-8 gap-y-12 md:grid-cols-2">
          {sites.map((s) => {
            const v = zh ? s.zh : s.en
            const domain = new URL(v.href).host
            return (
              <li key={s.id} className="flex flex-col">
                <a href={v.href} className="group block overflow-hidden rounded-xl border border-fd-border bg-fd-card shadow-sm">
                  <img
                    src={v.shot}
                    width={1200}
                    height={750}
                    loading="lazy"
                    alt={t('showcase.screenshot', { name: s.name })}
                    className="aspect-[16/10] w-full object-cover object-top transition-transform duration-300 group-hover:scale-[1.015]"
                  />
                </a>
                <h2 className="mt-5 text-xl font-semibold tracking-tight">{s.name}</h2>
                <p className="mt-2 text-fd-muted-foreground">{t(`showcase.${s.id}`)}</p>
                <a href={v.href} className="mt-4 w-fit text-sm font-medium text-fd-primary hover:underline">
                  {t('showcase.visit', { domain })} →
                </a>
              </li>
            )
          })}
        </ul>
      </main>
    </SiteShell>
  )
}

export const head = ({ loaderData }: { loaderData?: { title: string; description: string } }) => proseHead(loaderData)

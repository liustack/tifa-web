import { DocPage, docHead } from '@/components/doc-page'
import { page } from './route.gen'

export default function Doc() {
  return <DocPage data={page.useLoaderData()} />
}

export const head = docHead

import { DocsFrame } from '@/components/docs-frame'
import { layout } from './route.gen'

export default function DocsArea() {
  return <DocsFrame data={layout.useLoaderData()} />
}

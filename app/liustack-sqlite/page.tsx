import { LibraryPage, libraryHead } from '@/components/library-page'
import { page } from './route.gen'

export default function Page() {
  return <LibraryPage {...page.useLoaderData()} />
}

export const head = libraryHead

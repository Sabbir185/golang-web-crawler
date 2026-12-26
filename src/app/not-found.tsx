import { ButtonLink } from "@/components/ui/button";

export default function NotFound() {
  return (
    <div className="max-w-xl px-4 py-10 sm:px-8 lg:px-12">
      <h1 className="text-2xl font-semibold">There is no page at this address</h1>
      <p className="mb-8 mt-3 text-body">The link may be old or mistyped.</p>
      <ButtonLink href="/">Start a crawl</ButtonLink>
    </div>
  );
}

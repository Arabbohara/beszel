import { useId } from "react"

/** VegeCoop System Portal mark + name (replaces the Beszel wordmark). */
// className is accepted for compatibility with the old wordmark callers.
export function Logo(_props: { className?: string }) {
	const id = useId()

	return (
		<span role="img" aria-label="VegeCoop System Portal" className="inline-flex items-center gap-2">
			<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" className="h-7 w-7 shrink-0 md:h-8 md:w-8">
				<defs>
					<linearGradient id={id} x1="40" y1="24" x2="472" y2="488" gradientUnits="userSpaceOnUse">
						<stop offset="0" stopColor="#7CE8A4" />
						<stop offset="0.5" stopColor="#5CDD8B" />
						<stop offset="1" stopColor="#34C274" />
					</linearGradient>
				</defs>
				<rect x="16" y="16" width="480" height="480" rx="128" fill={`url(#${id})`} />
				<path d="M112 400 L150 362" fill="none" stroke="#fff" strokeWidth="28" strokeLinecap="round" />
				<path d="M140 372 C120 250 230 120 400 112 C392 282 262 392 140 372 Z" fill="#fff" />
				<path
					d="M160 352 L219.5 292.5 L198.3 235.9 L286.7 288.9 L269 243 L338 174"
					fill="none"
					stroke="#34C274"
					strokeWidth="20"
					strokeLinecap="round"
					strokeLinejoin="round"
				/>
			</svg>
			<span className="text-lg font-bold tracking-tight text-foreground md:text-xl">
				VegeCoop
			</span>
		</span>
	)
}

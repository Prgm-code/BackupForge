export function Skeleton({ lines = 3 }: { lines?: number }) {
	const items = Array.from(
		{ length: lines },
		(_, index) => `skeleton-${index}`,
	);
	return (
		<output className="skeleton-block" aria-label="Loading">
			{items.map((item) => (
				<div className="skeleton-line" key={item} />
			))}
		</output>
	);
}

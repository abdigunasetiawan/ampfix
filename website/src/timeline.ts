// Ranges are comma lists in ms: from "0,9000" to "1700" means 0-1700 and 9000 onwards.
export function visible(from: string, to: string | undefined, time: number) {
  const ends = (to || '').split(',').map(value => Number(value) || Infinity)
  return from.split(',').some((start, i) => time >= Number(start) && time < (ends[i] ?? Infinity))
}

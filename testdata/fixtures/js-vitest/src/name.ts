export function clean<T extends string>(name: T): string {
  if (name === '') throw new Error('empty name');
  return name.toUpperCase();
}

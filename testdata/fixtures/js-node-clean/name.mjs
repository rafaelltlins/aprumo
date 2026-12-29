export const clean = (name) => {
  const trimmed = name.trim();
  if (trimmed === '') throw new Error('empty name');
  return trimmed;
};

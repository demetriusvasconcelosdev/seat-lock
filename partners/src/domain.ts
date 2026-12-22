export type Session = {
  id: string;
  title: string;
  premium: number;
  standard: number;
};
export function validate(s: Session) {
  if (
    !s.title.trim() ||
    !Number.isInteger(s.standard) ||
    !Number.isInteger(s.premium) ||
    s.standard <= 0 ||
    s.premium < s.standard
  )
    throw Error("Tabela de preços inválida");
  return s;
}

import { Session, validate } from "./domain";
export interface Catalog {
  findOrCreate(s: Session): Promise<Session>;
}
export class ShowSession {
  constructor(private readonly catalog: Catalog) {}
  async execute() {
    const s = await this.catalog.findOrCreate(
      validate({
        id: "jazz",
        title: "Noite de jazz",
        premium: 12000,
        standard: 8000,
      }),
    );
    return validate(s);
  }
}

import { test } from "node:test";
import assert from "node:assert/strict";
import { validate } from "./domain";
test("Preço premium não pode ser inferior ao padrão", () => {
  assert.throws(() =>
    validate({ id: "t", title: "Teste", premium: 9, standard: 10 }),
  );
});

import "reflect-metadata";
import { Module, Controller, Get } from "@nestjs/common";
import { NestFactory } from "@nestjs/core";
import { PrismaClient } from "@prisma/client";
import { Catalog, ShowSession } from "./application";
import { Session } from "./domain";
class PrismaCatalog implements Catalog {
  private client = new PrismaClient();
  findOrCreate(s: Session) {
    return this.client.session.upsert({
      where: { id: s.id },
      create: s,
      update: {},
    });
  }
}
@Controller("sessions")
class PartnerController {
  constructor(private readonly show: ShowSession) {}
  @Get("jazz") current() {
    return this.show.execute();
  }
}
@Module({
  controllers: [PartnerController],
  providers: [
    {
      provide: ShowSession,
      useFactory: () => new ShowSession(new PrismaCatalog()),
    },
  ],
})
class PartnerModule {}
NestFactory.create(PartnerModule).then((app) => app.listen(8082, "127.0.0.1"));

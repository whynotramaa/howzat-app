import { useQuery } from "@tanstack/react-query";
import { useParam } from "../../app/params";
import type { Item, ItemView } from "../../data/gen/fees";
import { read } from "../../data/queries";
import { fullDate, money } from "../../lib/format";
import { t } from "../../strings.en";
import { Empty, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { Entries, FeeBadge, FeeFacts } from "./bits";

export function MyFees() {
  const fees = useQuery(read<Item[]>("/me/fees"));
  return (
    <Page title={t.fees.title} help={t.help.myFees} back="/progress">
      <Loaded from={fees}>
        {(items) =>
          items.length === 0 ? (
            <Empty icon="Receipt" title={t.fees.empty}>
              {t.fees.emptyMine}
            </Empty>
          ) : (
            <List>
              {items.map((item) => (
                <Row
                  key={item.id}
                  to={`/fees/${item.id}`}
                  title={`${item.label}, ${money(item.amount, item.currency)}`}
                  sub={t.fees.dueOn(fullDate(item.due_on))}
                  end={<FeeBadge status={item.status} />}
                />
              ))}
            </List>
          )
        }
      </Loaded>
    </Page>
  );
}

export function MyFee() {
  const fee = useQuery(read<ItemView>(`/me/fees/${useParam("fee")}`));
  return (
    <Page title={fee.data?.item.label ?? t.fees.title} back="/fees">
      <Loaded from={fee}>
        {({ item, entries }) => (
          <>
            <FeeFacts item={item} />
            <Section title={t.fees.entries}>
              <Entries entries={entries} currency={item.currency} />
            </Section>
          </>
        )}
      </Loaded>
    </Page>
  );
}

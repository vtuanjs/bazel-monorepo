import { Code, ConnectError } from "@connectrpc/connect";
import { useQuery } from "@connectrpc/connect-query";
import { HealthQuery, HealthService } from "@vtuanjsorg/api-client";
import { screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { connectMessage } from "@/lib/connect-error";

import { createMockTransport, renderWithProviders } from "./connect";

/**
 * A throwaway component that exercises the connect-query + transport wiring the
 * same way a real feature hook would.
 */
function HealthBadge() {
  const { data, error, isLoading } = useQuery(HealthQuery.check, { type: "" });
  if (isLoading) return <span>loading</span>;
  if (error) return <span role="alert">{connectMessage(error)}</span>;
  return <span>status: {data?.status}</span>;
}

describe("HealthBadge (connect-query over a mock transport)", () => {
  it("renders the status returned by the mocked RPC", async () => {
    const transport = createMockTransport(({ service }) => {
      service(HealthService, {
        check: () => ({ status: "SERVING" }),
      });
    });

    renderWithProviders(<HealthBadge />, { transport });

    await waitFor(() =>
      expect(screen.getByText("status: SERVING")).toBeInTheDocument(),
    );
  });

  it("surfaces a clean message when the RPC fails", async () => {
    const transport = createMockTransport(({ service }) => {
      service(HealthService, {
        check: () => {
          throw new ConnectError("backend is down", Code.Unavailable);
        },
      });
    });

    renderWithProviders(<HealthBadge />, { transport });

    const alert = await screen.findByRole("alert");
    // connectMessage strips the [unavailable] prefix that .message would carry.
    expect(alert).toHaveTextContent("backend is down");
  });
});

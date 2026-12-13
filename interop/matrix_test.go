package interop

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/interop/fork"
	"github.com/evcc-io/eebus-go/interop/upstream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// node is the plain-value API both fork.Node and upstream.Node provide.
type node interface {
	SKI() string
	Trust(ski string)
	Start() error
	Shutdown()
	Disconnect(ski string)
	Connected(ski string) bool
	Ready(uc string) bool

	Limit(uc string) (float64, bool, time.Duration, error)
	WriteLimit(uc string, value float64, active bool, duration time.Duration) error
	Failsafe(uc string) (float64, time.Duration, error)
	WriteFailsafe(uc string, power float64, duration time.Duration) error
	NominalMax(uc string) (float64, error)
	HeartbeatOK(uc string) bool
	SetLimit(uc string, value float64, active bool) error
	DenyWrites(deny bool)

	SetMeasurements(uc string, v float64) error
	SetPower(uc string, v float64) error
	Measurements(uc string) map[string]string
}

type stack struct {
	name string
	new  func(role string, port int) (node, error)
}

var stacks = []stack{
	{fork.Name, func(role string, port int) (node, error) { return fork.New(role, port) }},
	{upstream.Name, func(role string, port int) (node, error) { return upstream.New(role, port) }},
}

const (
	wait   = 30 * time.Second
	tick   = 50 * time.Millisecond
	settle = time.Second // time a write that must not arrive gets to arrive
)

func TestMain(m *testing.M) {
	fork.LogErrors = os.Getenv("INTEROP_LOG") != ""
	upstream.LogErrors = fork.LogErrors
	os.Exit(m.Run())
}

// rounds is the stress factor: INTEROP_ROUNDS, default 3.
func rounds() int {
	if n, err := strconv.Atoi(os.Getenv("INTEROP_ROUNDS")); err == nil && n > 0 {
		return n
	}
	return 3
}

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", ":0")
	require.NoError(t, err)
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// matrix runs fn for every combination of server and client stack.
func matrix(t *testing.T, serverRole, clientRole, uc string, fn func(t *testing.T, server, client node)) {
	for _, s := range stacks {
		for _, c := range stacks {
			t.Run(fmt.Sprintf("%s-%s/%s-%s", s.name, serverRole, c.name, clientRole), func(t *testing.T) {
				server, err := s.new(serverRole, freePort(t))
				require.NoError(t, err)
				client, err := c.new(clientRole, freePort(t))
				require.NoError(t, err)

				server.Trust(client.SKI())
				client.Trust(server.SKI())

				require.NoError(t, server.Start())
				t.Cleanup(server.Shutdown)
				require.NoError(t, client.Start())
				t.Cleanup(client.Shutdown)

				awaitReady(t, server, client, uc)
				fn(t, server, client)
			})
		}
	}
}

func awaitReady(t *testing.T, server, client node, uc string) {
	require.Eventually(t, func() bool {
		return server.Connected(client.SKI()) && client.Connected(server.SKI())
	}, wait, tick, "SHIP connection")
	require.Eventually(t, func() bool { return client.Ready(uc) }, wait, tick, "use case discovery")
}

type limit struct {
	value    float64
	active   bool
	duration time.Duration
}

// limitIs reports whether n sees want; the remaining duration may have ticked down.
// A zero duration in want is not compared: writing none keeps whatever was set before.
func limitIs(n node, uc string, want limit) func() bool {
	return func() bool {
		v, active, d, err := n.Limit(uc)
		return err == nil && v == want.value && active == want.active &&
			(want.duration == 0 || d <= want.duration && d > want.duration-time.Minute)
	}
}

func failsafeIs(n node, uc string, power float64, duration time.Duration) func() bool {
	return func() bool {
		p, d, err := n.Failsafe(uc)
		return err == nil && p == power && d == duration
	}
}

func testLimit(t *testing.T, uc string, sign float64) {
	matrix(t, "cs", "eg", uc, func(t *testing.T, cs, eg node) {
		// initial server data reaches the client
		v, active, d, err := cs.Limit(uc)
		require.NoError(t, err)
		require.Eventually(t, limitIs(eg, uc, limit{v, active, d}), wait, tick, "initial limit at eg")

		nominal, err := cs.NominalMax(uc)
		require.NoError(t, err)
		require.Eventually(t, func() bool {
			got, err := eg.NominalMax(uc)
			return err == nil && got == nominal
		}, wait, tick, "nominal max at eg")

		p, fd, err := cs.Failsafe(uc)
		require.NoError(t, err)
		require.Eventually(t, failsafeIs(eg, uc, p, fd), wait, tick, "initial failsafe at eg")

		// scenario 1: write limit
		want := limit{sign * 3000, true, time.Hour}
		require.NoError(t, eg.WriteLimit(uc, want.value, want.active, want.duration))
		require.Eventually(t, limitIs(cs, uc, want), wait, tick, "written limit at cs")
		require.Eventually(t, limitIs(eg, uc, want), wait, tick, "written limit at eg")

		// scenario 2: write failsafe, which is not negative for production either
		require.NoError(t, eg.WriteFailsafe(uc, 2500, 3*time.Hour))
		require.Eventually(t, failsafeIs(cs, uc, 2500, 3*time.Hour), wait, tick, "written failsafe at cs")
		require.Eventually(t, failsafeIs(eg, uc, 2500, 3*time.Hour), wait, tick, "written failsafe at eg")

		// scenario 3: heartbeat, both directions
		require.Eventually(t, func() bool { return cs.HeartbeatOK(uc) }, wait, tick, "eg heartbeat at cs")
		require.Eventually(t, func() bool { return eg.HeartbeatOK(uc) }, wait, tick, "cs heartbeat at eg")

		// deactivating keeps the value
		want = limit{sign * 3000, false, 0}
		require.NoError(t, eg.WriteLimit(uc, want.value, want.active, want.duration))
		require.Eventually(t, limitIs(cs, uc, want), wait, tick, "deactivated limit at cs")
		require.Eventually(t, limitIs(eg, uc, want), wait, tick, "deactivated limit at eg")

		// a change made on the controllable system reaches the energy guard
		want = limit{sign * 1500, true, 0}
		require.NoError(t, cs.SetLimit(uc, want.value, want.active))
		require.Eventually(t, limitIs(eg, uc, want), wait, tick, "local limit change at eg")
	})
}

// testRejects sends writes the controllable system must not apply: invalid by spec, or denied by the app.
func testRejects(t *testing.T, uc string, sign float64) {
	matrix(t, "cs", "eg", uc, func(t *testing.T, cs, eg node) {
		good := limit{sign * 3000, true, time.Hour}
		const power, duration = 2500.0, 3 * time.Hour

		// retried: right after discovery the energy guard has not read the descriptions yet
		restore := func() {
			require.Eventually(t, func() bool {
				return eg.WriteLimit(uc, good.value, good.active, good.duration) == nil &&
					eg.WriteFailsafe(uc, power, duration) == nil
			}, wait, time.Second, "valid writes")
			require.Eventually(t, limitIs(cs, uc, good), wait, tick, "valid limit at cs")
			require.Eventually(t, failsafeIs(cs, uc, power, duration), wait, tick, "valid failsafe at cs")
		}
		restore()

		for _, tc := range []struct {
			name  string
			deny  bool
			write func() error
			fails bool // the write reports its result, so it has to report an error
		}{
			// LPC TS and LPP TS 2.8.1: consumption limit >= 0, production limit <= 0
			{"limit with wrong sign", false, func() error { return eg.WriteLimit(uc, -sign*1000, true, time.Hour) }, true},
			// LPC TS and LPP TS 2.8.1: failsafe active power limit >= 0
			{"negative failsafe power", false, func() error { return eg.WriteFailsafe(uc, -1, duration) }, false},
			{"failsafe duration below 2h", false, func() error { return eg.WriteFailsafe(uc, power, time.Hour) }, false},
			{"failsafe duration above 24h", false, func() error { return eg.WriteFailsafe(uc, power, 25*time.Hour) }, false},
			{"denied limit", true, func() error { return eg.WriteLimit(uc, sign*1234, true, time.Hour) }, true},
			{"denied failsafe", true, func() error { return eg.WriteFailsafe(uc, 1234, 4*time.Hour) }, false},
		} {
			cs.DenyWrites(tc.deny)
			err := tc.write()
			if tc.fails {
				assert.Error(t, err, tc.name)
			}

			time.Sleep(settle)
			assert.True(t, limitIs(cs, uc, good)(), "%s: limit at cs changed", tc.name)
			assert.True(t, failsafeIs(cs, uc, power, duration)(), "%s: failsafe at cs changed", tc.name)

			cs.DenyWrites(false)
			restore()
		}
	})
}

func TestLPC(t *testing.T) { testLimit(t, "lpc", 1) }
func TestLPP(t *testing.T) { testLimit(t, "lpp", -1) }

func TestLPCRejects(t *testing.T) { testRejects(t, "lpc", 1) }
func TestLPPRejects(t *testing.T) { testRejects(t, "lpp", -1) }

func testMeasurements(t *testing.T, serverRole, uc string) {
	matrix(t, serverRole, "ma", uc, func(t *testing.T, server, ma node) {
		inSync := func(msg string) {
			want := server.Measurements(uc)
			require.NotEmpty(t, want)
			require.EventuallyWithT(t, func(c *assert.CollectT) {
				assert.Equal(c, want, ma.Measurements(uc))
			}, wait, tick, msg)
		}

		// first value travels by read, the second by notify
		for _, v := range []float64{100, 200} {
			require.NoError(t, server.SetMeasurements(uc, v))
			inSync("all values")
		}

		// a single value must not drop the others
		require.NoError(t, server.SetPower(uc, 300))
		inSync("partial update")

		// after a reconnect the appliance has the current data again
		ma.Disconnect(server.SKI())
		awaitReady(t, server, ma, uc)
		inSync("after reconnect")

		require.NoError(t, server.SetPower(uc, 400))
		inSync("update after reconnect")
	})
}

func TestMPC(t *testing.T)  { testMeasurements(t, "mu", "mpc") }
func TestMGCP(t *testing.T) { testMeasurements(t, "gcp", "mgcp") }

// TestStress overlays reconnect churn and concurrent writes on the LPC pair.
func TestStress(t *testing.T) {
	const uc = "lpc"

	matrix(t, "cs", "eg", uc, func(t *testing.T, cs, eg node) {
		for round := range rounds() {
			// concurrent writes: any one may win, but both sides must agree on it
			var wg sync.WaitGroup
			for i := range 20 {
				wg.Go(func() {
					_ = eg.WriteLimit(uc, float64(1000+100*round+i), true, time.Hour)
				})
			}
			wg.Wait()

			require.Eventually(t, func() bool {
				a, _, _, err1 := cs.Limit(uc)
				b, _, _, err2 := eg.Limit(uc)
				return err1 == nil && err2 == nil && a == b && a >= 1000
			}, wait, tick, "round %d: cs and eg disagree after concurrent writes", round)

			// churn: drop the connection, both sides must recover and still work
			if round%2 == 0 {
				eg.Disconnect(cs.SKI())
			} else {
				cs.Disconnect(eg.SKI())
			}
			awaitReady(t, cs, eg, uc)

			want := limit{float64(5000 + round), true, time.Hour}
			require.Eventually(t, func() bool {
				return eg.WriteLimit(uc, want.value, want.active, want.duration) == nil
			}, wait, time.Second, "round %d: write after reconnect", round)
			require.Eventually(t, limitIs(cs, uc, want), wait, tick, "round %d: limit at cs after reconnect", round)
			require.Eventually(t, limitIs(eg, uc, want), wait, tick, "round %d: limit at eg after reconnect", round)
		}
	})
}

{
  description = "go-cqrs-lite — Lightweight CQRS library for Go";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    # templ generator, pinned by tag: the emitted *_templ.go must match the
    # templ RUNTIME the go.mod files resolve (fleet floor v0.3.1100 — the
    # 2026-11-05 alignment). nixpkgs ships an older templ (v0.3.1020) whose
    # codegen emits templ.JoinURLErrs/ResolveAttributeValue calls that the
    # v0.3.1100 runtime removed; gating on it flipped catalog/docserver
    # back to 1020-era form three times (whipsaw rounds 1-3, see 17687ea56)
    # and broke every consumer workspace. Drop this pin when nixpkgs ships
    # templ >= 0.3.1100.
    templ = {
      url = "git+https://github.com/a-h/templ?ref=refs/tags/v0.3.1100";
    };
    # NOTE: deliberately NOT github:nix-systems/default — that list includes
    # x86_64-darwin, which nixpkgs unstable (26.11+) no longer supports; keeping
    # it failed every flake-wide walk (flake show / flake check / tooling
    # discovery) on the unsupported-system evaluation error. The supported
    # systems are inlined in mkFlake below.

    # Build infrastructure for distributable CLI packages (cmd/cqrs-lint/v4, etc.)
    # flake=false tarballs fetched via GitHub (HTTPS) — used as local replace
    # targets by mkPreparedSource so the Nix sandbox can build deps without
    # network access. Only go-finding is private (GOPRIVATE); the rest are
    # public repos. Using github: URLs (not git+ssh://) avoids requiring SSH
    # keys at eval/build time.
    go-nix-helpers = {
      url = "github:LarsArtmann/go-nix-helpers?ref=master";
      flake = false;
    };
    go-finding = {
      url = "github:LarsArtmann/go-finding?ref=master";
      flake = false;
    };
    cmdguard = {
      url = "github:LarsArtmann/cmdguard?ref=master";
      flake = false;
    };
    go-output = {
      url = "github:LarsArtmann/go-output?ref=master";
      flake = false;
    };
    gogenfilter = {
      url = "github:LarsArtmann/gogenfilter?ref=master";
      flake = false;
    };
    go-branded-id = {
      url = "github:LarsArtmann/go-branded-id?ref=master";
      flake = false;
    };
    samber-do-auditlog = {
      url = "github:LarsArtmann/samber-do-auditlog?ref=master";
      flake = false;
    };
    go-atomic-write = {
      url = "github:LarsArtmann/go-atomic-write?ref=master";
      flake = false;
    };
    go-error-family = {
      url = "github:LarsArtmann/go-error-family?ref=master";
      flake = false;
    };
    go-ndjson = {
      url = "github:LarsArtmann/go-ndjson?ref=master";
      flake = false;
    };
    # md-go-validator upstream gained this dep (rev 7642823, 2026-11 lock
    # bump); pinned hermetically like the siblings so the docs gate keeps
    # building sandboxed.
    go-compliance = {
      url = "github:LarsArtmann/go-compliance?ref=master";
      flake = false;
    };
    # Source of the md-go-validator docs gate (consumed flake=false and built
    # via mkPreparedSource below — the tool's own flake fetches go-finding via
    # git+ssh, which CI sandboxes cannot do; this mirrors the cqrs-lint build).
    md-go-validator = {
      url = "github:LarsArtmann/md-go-validator?ref=master";
      flake = false;
    };
  };

  outputs =
    inputs@{
      self,
      flake-parts,
      treefmt-nix,
      templ,
      go-nix-helpers,
      go-finding,
      cmdguard,
      go-output,
      gogenfilter,
      go-branded-id,
      samber-do-auditlog,
      go-atomic-write,
      go-error-family,
      go-ndjson,
      go-compliance,
      md-go-validator,
      ...
    }:
    let
      version = self.rev or self.dirtyRev or "dev";

      # Go toolchain for the whole flake. Was a go.dev-tarball pin at 1.26.6
      # while nixpkgs shipped 1.26.5 and the workspace floor was >= 1.26.6.
      # 2026-09-19: the documented re-pin condition fired — the go-finding
      # v1.11 adoption pushed some module floors (e.g. go-finding/toolsdk)
      # to >= 1.27.1, which nixpkgs' go_1_26 (1.26.7) cannot satisfy, so the
      # toolchain moves to nixpkgs' go_1_27 (GOTOOLCHAIN=local forbids
      # sandbox toolchain downloads).
      goToolchain = pkgs: pkgs.go_1_27;

      # LarsArtmann deps replaced with flake-input sources by mkPreparedSource
      # so sandbox builds never fetch them over the network (go-finding is the
      # only truly private one; the rest are public but pinned hermetically).
      # Shared by cqrs-lint and md-go-validator — extra replaces are harmless
      # no-ops for modules a target does not use.
      preparedDeps = {
        "github.com/larsartmann/go-finding" = go-finding;
        "github.com/larsartmann/cmdguard/v5" = cmdguard;
        "github.com/larsartmann/go-output" = go-output;
        "github.com/LarsArtmann/gogenfilter/v3" = gogenfilter;
        "github.com/larsartmann/go-branded-id" = go-branded-id;
        "github.com/larsartmann/samber-do-auditlog" = samber-do-auditlog;
        "github.com/larsartmann/go-atomic-write" = go-atomic-write;
        "github.com/larsartmann/go-error-family" = go-error-family;
        "github.com/larsartmann/go-ndjson" = go-ndjson;
        "github.com/larsartmann/go-compliance" = go-compliance;
      };
      preparedSubModules = {
        "github.com/larsartmann/go-finding" = [ "pipeline" ];
        "github.com/larsartmann/go-output" = [
          "d2"
          "daghtml"
          "delimited"
          "escape"
          "graph/v4"
          "markdown"
          "markup"
          "plantuml"
          "serialization"
          "table"
          "testhelpers"
          "testhelpers/graphtest"
          "tree"
        ];
      };

      mkPreparedSourceFn =
        pkgs:
        import (go-nix-helpers + "/mkPreparedSource.nix") {
          inherit pkgs;
          inherit (pkgs) lib;
          goPkg = goToolchain pkgs;
        };

      # Prepared source for building cmd/cqrs-lint/v4 as a distributable binary.
      mkCqrsLintSource = pkgs: mkCliSource "cqrs-lint" pkgs;

      # Prepared source for any distributable CLI under cmd/<name>/v4. Every
      # cmd module has its own go.mod; the shared replaces keep the sandbox
      # off the network (go-finding is private, the rest are pinned anyway).
      mkCliSource =
        name: pkgs:
        mkPreparedSourceFn pkgs {
          inherit name;
          inherit version;
          src = builtins.path {
            path = ./cmd/${name}/v4;
            name = "source";
            filter =
              path: _type:
              !(builtins.elem (baseNameOf path) [
                "flake.lock"
                ".envrc"
                "CONTRIBUTING.md"
                "README.md"
              ]);
          };
          deps = preparedDeps;
          subModules = preparedSubModules;
          # Public proxy-served modules that match the private-dep pattern:
          # the go-cqrs-lite siblings a cmd module imports at a released
          # version, plus go-etag, go-sqlitestore, go-flightrecorder, go-sse.
          publicDeps = [
            "github.com/larsartmann/go-etag/entitytag"
            "github.com/larsartmann/go-etag/server"
            "github.com/larsartmann/go-sqlitestore"
            "github.com/larsartmann/go-codec"
            "github.com/larsartmann/go-flightrecorder"
            "github.com/larsartmann/go-sse"
            "github.com/larsartmann/go-cqrs-lite"
          ];
        };

      # One distributable CLI built from cmd/<name>/v4 (standalone module).
      mkCli =
        pkgs: name: description: vendorHash:
        (pkgs.buildGoModule.override { go = goToolchain pkgs; }) {
          pname = name;
          inherit version;

          src = mkCliSource name pkgs;

          inherit vendorHash;
          proxyVendor = true;

          subPackages = [ "." ];

          ldflags = [
            "-s"
            "-w"
            "-X main.commitHash=${builtins.substring 0 7 (self.rev or self.dirtyRev or "dev")}"
            "-X main.buildDate=${self.lastModifiedDate or "unknown"}"
          ];

          env = {
            CGO_ENABLED = "0";
            GOWORK = "off";
          };

          preBuild = ''
            export HOME=$TMPDIR
            go mod tidy
          '';

          doCheck = false;

          meta = with pkgs.lib; {
            inherit description;
            license = licenses.mit;
            maintainers = [
              {
                name = "Lars Artmann";
                github = "LarsArtmann";
              }
            ];
            mainProgram = name;
            platforms = platforms.unix;
          };
        };

      # Prepared source for the md-go-validator docs gate binary.
      mkMdGoValidatorSource =
        pkgs:
        mkPreparedSourceFn pkgs {
          name = "md-go-validator";
          inherit version;
          src = md-go-validator;
          deps = preparedDeps;
          subModules = preparedSubModules;
        };
    in
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "aarch64-linux"
        "x86_64-linux"
        "aarch64-darwin"
      ];

      imports = [
        treefmt-nix.flakeModule
      ];

      # NixOS support for go-cqrs-lite deployments (ADR-0165): the module
      # renders DeploymentConfig JSON per deployment, fills the standard
      # topology, and auto-provisions postgres/sqlite. The service UNIT stays
      # app-owned (cqrs.lib.hardenedService provides the fragment).
      flake.nixosModules = {
        cqrs = import ./nix/nixos/cqrs.nix;
        default = import ./nix/nixos/cqrs.nix;
      };

      perSystem =
        {
          config,
          pkgs,
          system,
          ...
        }:
        let
          inherit (pkgs) lib;
          goPkg = goToolchain pkgs;
          templPkg = templ.packages.${system}.default;

          # Empty since Go 1.27 graduated encoding/json/v2 — the
          # "goexperiment.jsonv2" build tag and GOEXPERIMENT=jsonv2 are
          # no-ops. Keep the mechanism for future experiments.
          goTags = [ ];
          tagFlags = builtins.concatStringsSep " " (map (t: "-tags=${t}") goTags);

          testModules = [
            "event/v4"
            "command/v4"
            "commandlifecycle/v4"
            "commandlifecycle/projections/v4"
            "query/v4"
            "decider/v4"
            "id/v4"
            "dispatcher/v4"
            "schema/v4"
            "snapshot/v4"
            "dedup/v4"
            "deriver/v4"
            "graph/v4"
            "metadata/v4"
            "projection/v4"
            "projectionhost/v4"
            "queue/v4"
            "queue/sqlite/v4"
            "queue/postgres/v4"
            "queue/mysql/v4"
            "record/v4"
            "scenario/v4"
            "scheduling/v4"
            "claiming/v4"
            "scheduling/engine/v4"
            "scheduling/sqlstore/v4"
            "storage/memory/v4"
            "storage/pebble/v4"
            "storage/turso/v4"
            "catalog/v4"
            "middleware/v4"
            "integration/v4"
            "prometheus/v4"
            "signing/v4"
            "storage/v4"
            "storage/backuptest/v4"
            "storage/bbolt/v4"
            "watermill/v4"
            "encryption/v4"
            "kv/v4"
            "listing/v4"
            "search/v4"
            "otel/v4"
            "otel/otlp/v4"
            "testutil/v4"
            "testutil/mysqltestcontainer/v4"
            "testutil/pgtestcontainer/v4"
            "stack/v4"
            "stack/bbolt/v4"
            "stack/memory/v4"
            "stack/metaengine/v4"
            "stack/sqlite/v4"
            "stack/duckdb/v4"
            "stack/pebble/v4"
            "stack/postgres/v4"
            "stack/mysql/v4"
            "stack/turso/v4"
            "stack/bench/v4"
            "benchkit/v4"
            "cmd/api-stability/v4"
            "cmd/cqrs-gen/v4"
            "cmd/cqrs-lint/v4"
            "cmd/cqrs-bench/v4"
            "cmd/cqrs-upgrade/v4"
            "cmd/doc-check/v4"
            "idempotency/sqlstore/v4"
            "metaengine/v4"
            "metaengine/badgerengine/v4"
            "metaengine/bench/v4"
            "metaengine/bboltengine/v4"
            "metaengine/dgraphengine/v4"
            "metaengine/duckdbengine/v4"
            "metaengine/graphadapter/v4"
            "metaengine/pebbleengine/v4"
            "metaengine/otelobserver/v4"
            "metaengine/projectionadapter/v4"
            "metaengine/sqliteengine/v4"
            "metaengine/bigtableengine/v4"
            "metaengine/tursoengine/v4"
            "metaengine/pgengine/v4"
            "metaengine/irohengine/v4"
            "metaengine/irohengine/loopback/v4"
            "metaengine/irohengine/quic/v4"
            "metaengine/mysqlengine/v4"
            "core/v5"
            "system/v4"
            "system/integration/v4"
            "systemcatalog/v4"
            "systemscenario/v4"
            "systemtest/v4"
          ];
          modulePaths = builtins.concatStringsSep " " (map (m: "./${m}/...") testModules);

          # Stateful modules for the nightly repeat leg (#test-repeat): suites
          # that own mutable state, ticking clocks, connections or goroutines,
          # where -count>1 / -cpu=1,4 / shuffle actually change the outcome.
          repeatModules = map (m: "./${m}/...") [
            "decider/v4"
            "event/v4"
            "command/v4"
            "query/v4"
            "commandlifecycle/v4"
            "commandlifecycle/projections/v4"
            "dedup/v4"
            "idempotency/sqlstore/v4"
            "kv/v4"
            "metaengine/v4"
            "metaengine/sqliteengine/v4"
            "projectionhost/v4"
            "scheduling/v4"
            "scheduling/engine/v4"
            "snapshot/v4"
            "storage/memory/v4"
            "storage/pebble/v4"
            "storage/bbolt/v4"
            "system/v4"
            "watermill/v4"
          ];

          # All modules are linted.
          lintModules = testModules;

          # Example module dirs (no trailing ./... — examplePaths derives
          # the build pattern, #test-examples iterates the dirs).
          exampleModules = [
            "example/getting-started"
            "example/goal-shaped-app"
            "example/graph-native"
            "example/mesh-demo"
            "example/metaengine-quickstart"
            "example/readme-quickstart"
            "example/scheduler-engine-status"
            "example/scheduler-otel-status"
            "example/standard-topology"
            "example/taskmanager"
          ];

          examplePaths = builtins.concatStringsSep " " (map (m: "./${m}/...") exampleModules);

          allPaths = "${modulePaths} ${examplePaths}";

          mkApp = name: runtimeInputs: text: {
            type = "app";
            program = "${pkgs.writeShellApplication { inherit name runtimeInputs text; }}/bin/${name}";
          };

          goModules = [
            goPkg
            pkgs.gcc
          ];

          # Build NixOS VMs from module configs (Linux only).
          # Each produces a derivation with bin/run-nixos-vm that starts QEMU.
          mkNixOSVM =
            module:
            (import (pkgs.path + "/nixos/lib/eval-config.nix") {
              system = null; # set via nixpkgs.hostPlatform module instead
              modules = [
                {
                  nixpkgs.hostPlatform = pkgs.stdenv.hostPlatform.system;
                }
                module
              ];
            }).config.system.build.vm;

          pgVM = mkNixOSVM ./nix/vm/postgres.nix;
          mysqlVM = mkNixOSVM ./nix/vm/mysql.nix;

          # NixOS VM test: verify the Postgres module boots correctly and
          # JSONB operations work (used by pgengine for json_extract pushdown).
          # Runs via `nix flake check` on x86_64-linux.
          pgServiceTest = pkgs.testers.runNixOSTest {
            name = "postgres-service-health";

            nodes.machine =
              {
                pkgs,
                ...
              }:
              {
                imports = [ ./nix/vm/postgres.nix ];
                environment.systemPackages = [ pkgs.postgresql_16 ];
              };

            testScript = ''
              machine.start()
              machine.wait_for_unit("postgresql")
              machine.wait_for_open_port(5432)

              # Create the test database (initialScript may not run on cached VMs)
              machine.succeed("sudo -u postgres createdb cqrs_test 2>/dev/null || true")
              machine.succeed("sudo -u postgres psql -d cqrs_test -c 'SELECT 1'")

              # Verify version
              version = machine.succeed("sudo -u postgres psql -tAc 'SHOW server_version'").strip()
              print(f"PostgreSQL version: {version}")

              # Test JSON operations (used by pgengine for json_extract pushdown)
              machine.succeed(
                "sudo -u postgres psql -d cqrs_test -c "
                "\"CREATE TABLE IF NOT EXISTS cqrs_kv (key TEXT PRIMARY KEY, value JSONB)\""
              )
              machine.succeed(
                "sudo -u postgres psql -d cqrs_test -c "
                "\"INSERT INTO cqrs_kv VALUES ('test', '{\\\"status\\\":\\\"active\\\"}') "
                "ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value\""
              )
              result = machine.succeed(
                "sudo -u postgres psql -d cqrs_test -tAc "
                "\"SELECT value->>'status' FROM cqrs_kv WHERE key = 'test'\""
              ).strip()
              assert result == "active", f"JSONB query returned '{result}', expected 'active'"

              # Test LISTEN/NOTIFY (Postgres capability — foundation for
              # any future distributed-bus implementation)
              machine.succeed(
                "sudo -u postgres psql -d cqrs_test -c "
                "\"NOTIFY cqrs_events, '{\\\"type\\\":\\\"user.created\\\",\\\"id\\\":\\\"evt-1\\\"}'\""
              )

              print("PostgreSQL service health verified")
            '';
          };

          # ADR-0165 example binary (F24): example/standard-topology is a
          # standalone module with NO local replaces (proxy-resolvable since
          # system v4.18.0), so a plain buildGoModule package works. The
          # cqrs-vm NixOS test runs it against the module's rendered config
          # — the full story: dispatch over postgres peer auth, projection
          # fold into the sqlite file, query read back.
          standardTopologyExample = (pkgs.buildGoModule.override { go = goPkg; }) {
            pname = "standard-topology";
            inherit version;

            src = "${self}/example/standard-topology";

            vendorHash = "sha256-p1NioX1xeL3ca2ua1ClN3i/lhK/YzVuYVxTfPDM6XrA=";

            proxyVendor = true;
            subPackages = [ "." ];

            ldflags = [
              "-s"
              "-w"
            ];

            env = {
              CGO_ENABLED = "0";
              GOWORK = "off";
            };

            preBuild = ''
              export HOME=$TMPDIR
              go mod tidy
            '';

            doCheck = false;

            meta = {
              description = "ADR-0165 standard-topology example binary (NixOS module test leg)";
              mainProgram = "standard-topology";
              platforms = pkgs.lib.platforms.unix;
            };
          };

          # NixOS VM test (ADR-0165): flake.nixosModules.cqrs boots with a
          # standard-topology deployment — rendered config on disk, postgres
          # provisioned, the PEER-AUTH contract proven on hardware, the
          # config readable by the service user, and the example binary
          # running the full story against the rendered config.
          cqrsServiceTest = pkgs.testers.runNixOSTest {
            name = "cqrs-nixos-module";

            nodes.machine =
              {
                config,
                ...
              }:
              {
                imports = [ ./nix/vm/cqrs.nix ];
                environment.systemPackages = [
                  config.services.postgresql.finalPackage
                  standardTopologyExample
                ];
              };

            testScript = ''
              machine.start()
              machine.wait_for_unit("postgresql")

              # 0. Provisioning settles AFTER the unit is active (ensureUsers
              #    rides ExecStartPost): poll until the role exists, or the
              #    peer-auth asserts below race first-boot provisioning (the
              #    2026-11-08 rerun caught the green-twice timing luck).
              machine.wait_until_succeeds(
                "sudo -u postgres psql -tAc"
                " \"SELECT 1 FROM pg_roles WHERE rolname='cqrs_demo_primary'\" | grep -q 1"
              )

              # 1. The rendered DeploymentConfig is on disk with the
              #    peer-socket DSN and the standard instance triple.
              cfg = machine.succeed("cat /etc/cqrs/demo/deployment.json")
              assert "postgres:///cqrs_demo_primary?host=/run/postgresql&user=cqrs_demo_primary" in cfg, cfg
              assert '"role":"source-of-truth"' in cfg, cfg
              assert '"role":"queries"' in cfg, cfg
              assert '"role":"projections"' in cfg, cfg
              assert "file:/var/lib/cqrs/demo/proj.db" in cfg, cfg

              # 2. THE contract: the service user connects via peer auth
              #    (pg_ident map cqrs_peer: cqrs-demo -> cqrs_demo_primary).
              out = machine.succeed(
                "sudo -u cqrs-demo psql -h /run/postgresql"
                " -U cqrs_demo_primary -d cqrs_demo_primary -tAc 'SELECT 1'"
              ).strip()
              assert out == "1", f"peer-auth query returned {out!r}"

              # 3. The provisioned role OWNS the database (ensureDBOwnership).
              owner = machine.succeed(
                "sudo -u postgres psql -tAc \"SELECT pg_get_userbyid(datdba)"
                " FROM pg_database WHERE datname='cqrs_demo_primary'\""
              ).strip()
              assert owner == "cqrs_demo_primary", f"owner is {owner!r}"

              # 4. The map is scoped: another OS user must NOT reach the role.
              machine.fail(
                "sudo -u postgres psql -h /run/postgresql"
                " -U cqrs_demo_primary -d cqrs_demo_primary -tAc 'SELECT 1'"
              )

              # 5. Config readability by the SERVICE user (f-13): the
              #    module renders /etc/cqrs/<name>/deployment.json
              #    world-readable — the service fragment's config env var
              #    must actually be loadable by the user that runs it.
              readable = machine.succeed(
                "sudo -u cqrs-demo cat /etc/cqrs/demo/deployment.json"
              )
              assert "cqrs_demo_primary" in readable, readable

              # 6. The example binary runs the FULL story against the
              #    rendered config (F24): load deployment.json, compose the
              #    system, dispatch note.create over the postgres peer
              #    socket, fold the projection into the sqlite state dir,
              #    read the view back. The state dir is pre-created exactly
              #    as systemd StateDirectory would own it for the real
              #    service (the test VM composes no ExecStart).
              machine.succeed(
                "install -d -o cqrs-demo -g cqrs-demo /var/lib/cqrs/demo"
              )
              story = machine.succeed(
                "sudo -u cqrs-demo sh -c 'cd /tmp && standard-topology"
                " --config /etc/cqrs/demo/deployment.json'"
              )
              assert "standard topology works" in story, story
              assert "NoteView" in story, story

              print("cqrs NixOS module: config + peer-auth provisioning + example binary verified")
            '';
          };

          # NixOS VM test: verify the MySQL/MariaDB module boots correctly.
          mysqlServiceTest = pkgs.testers.runNixOSTest {
            name = "mysql-service-health";

            nodes.machine =
              {
                ...
              }:
              {
                imports = [ ./nix/vm/mysql.nix ];
              };

            testScript = ''
              machine.start()
              machine.wait_for_unit("mysql")
              machine.wait_for_open_port(3306)

              # Set password for the cqrs user (ensureUsers doesn't support passwords)
              machine.succeed("mysql -u root -e \"ALTER USER 'cqrs'@'localhost' IDENTIFIED BY 'cqrs'; FLUSH PRIVILEGES;\" 2>/dev/null || true")
              machine.succeed("mysql -u root -e \"CREATE USER IF NOT EXISTS 'cqrs'@'%' IDENTIFIED BY 'cqrs'; GRANT ALL PRIVILEGES ON *.* TO 'cqrs'@'%' WITH GRANT OPTION; FLUSH PRIVILEGES;\"")

              # Verify the database and user exist
              machine.succeed("mysql -h 127.0.0.1 -u cqrs --password=cqrs cqrs_test -e 'SELECT 1'")

              # Verify it's MariaDB or MySQL
              version = machine.succeed("mysql -h 127.0.0.1 -u cqrs --password=cqrs cqrs_test -N -e 'SELECT VERSION()'").strip()
              print(f"MySQL version: {version}")

              # Test JSON operations (used by the MySQL dialect)
              machine.succeed(
                "mysql -h 127.0.0.1 -u cqrs --password=cqrs cqrs_test -e "
                "\"CREATE TABLE IF NOT EXISTS cqrs_kv (k VARCHAR(255) PRIMARY KEY, v JSON)\""
              )
              machine.succeed(
                "mysql -h 127.0.0.1 -u cqrs --password=cqrs cqrs_test -e "
                "\"INSERT INTO cqrs_kv VALUES ('test', '{\\\"status\\\":\\\"active\\\"}') "
                "ON DUPLICATE KEY UPDATE v = VALUES(v)\""
              )
              result = machine.succeed(
                "mysql -h 127.0.0.1 -u cqrs --password=cqrs cqrs_test -N -e "
                "\"SELECT JSON_EXTRACT(v, '$.status') FROM cqrs_kv WHERE k = 'test'\""
              ).strip()
              assert result == '"active"', f"JSON query returned '{result}', expected '\"active\"'"

              print("MySQL service health verified")
            '';
          };

          # NixOS nspawn container test: same MySQL health checks as mysqlServiceTest
          # but ~10x faster (~15s vs ~131s) because systemd-nspawn shares the host
          # kernel — no full QEMU VM boot. Requires the `uid-range` systemd feature
          # and `auto-allocate-uids` on the host (see AGENTS.md → nspawn setup).

          # DuckDB CGo VM test: verify the DuckDB C++ engine works in a hermetic
          # NixOS VM. Tests columnar operations used by the metaengine/v4/duckdbengine.
          duckdbTest = pkgs.testers.runNixOSTest {
            name = "duckdb-cgo-health";

            nodes.machine =
              { pkgs, ... }:
              {
                environment.systemPackages = [ pkgs.duckdb ];
              };

            testScript = ''
              machine.start()
              machine.wait_for_unit("multi-user.target")

              # Create database and table (matches CQRS event schema)
              machine.succeed("duckdb /tmp/test.db -c \"CREATE TABLE events (type VARCHAR, payload JSON, version INTEGER)\"")

              # Insert sample data
              machine.succeed("duckdb /tmp/test.db -c \"INSERT INTO events VALUES ('user.created', '{\\\"name\\\":\\\"alice\\\"}', 1)\"")
              machine.succeed("duckdb /tmp/test.db -c \"INSERT INTO events VALUES ('user.created', '{\\\"name\\\":\\\"bob\\\"}', 1)\"")
              machine.succeed("duckdb /tmp/test.db -c \"INSERT INTO events VALUES ('user.updated', '{\\\"name\\\":\\\"alice2\\\"}', 2)\"")

              # GROUP BY aggregation (used by metaengine/v4 counter ADT)
              result = machine.succeed("duckdb /tmp/test.db -s \"SELECT type, COUNT(*) FROM events GROUP BY type ORDER BY type\"")
              assert "user.created" in result and "user.updated" in result, f"GROUP BY failed: {result}"

              # JSON extraction (used by duckdbengine pushdown)
              result = machine.succeed("duckdb /tmp/test.db -s \"SELECT payload->>'name' FROM events WHERE version = 1 ORDER BY 1\"")
              assert "alice" in result and "bob" in result, f"JSON extraction failed: {result}"

              # SUM / AVG aggregation (used by metaengine/v4 counter ADT)
              result = machine.succeed("duckdb /tmp/test.db -s \"SELECT SUM(version) FROM events\"")
              assert "4" in result, f"SUM aggregation failed: {result}"

              print("DuckDB CGo health verified (columnar, JSON, aggregation)")
            '';
          };

          # Turso libSQL server VM test: verify sqld boots and serves queries.
          # This validates the remote sync path used by storage/turso/v4/sync.go.
          tursoTest = pkgs.testers.runNixOSTest {
            name = "turso-libsql-health";

            nodes.machine =
              { pkgs, ... }:
              {
                # sqld (libSQL server) as a systemd service
                systemd.services.sqld = {
                  description = "libSQL Server (sqld)";
                  wantedBy = [ "multi-user.target" ];
                  after = [ "network.target" ];
                  serviceConfig = {
                    ExecStart = "${pkgs.sqld}/bin/sqld --http-listen-addr 127.0.0.1:8080 --db-path /var/lib/sqld/data.sqld";
                    StateDirectory = "sqld";
                    DynamicUser = true;
                  };
                };
                environment.systemPackages = [ pkgs.curl ];
              };

            testScript = ''
              machine.start()
              machine.wait_for_unit("sqld")
              machine.wait_for_open_port(8080)

              # Give sqld a moment to finish DB initialization
              import time
              time.sleep(2)

              # Verify the HTTP server responds
              machine.succeed("curl -sf http://127.0.0.1:8080/health || curl -sf http://127.0.0.1:8080/ || true")

              # Create table via v2 pipeline API
              machine.succeed(
                "curl -sf -X POST http://127.0.0.1:8080/v2/pipeline "
                "-H 'Content-Type: application/json' "
                "-d '{\"requests\":[{\"type\":\"execute\",\"stmt\":{\"sql\":\"CREATE TABLE events (id INTEGER PRIMARY KEY, type TEXT)\"}}]}'"
              )

              # Insert data
              machine.succeed(
                "curl -sf -X POST http://127.0.0.1:8080/v2/pipeline "
                "-H 'Content-Type: application/json' "
                "-d '{\"requests\":[{\"type\":\"execute\",\"stmt\":{\"sql\":\"INSERT INTO events (type) VALUES (\\\"created\\\")\"}}]}'"
              )

              # Query and verify
              result = machine.succeed(
                "curl -sf -X POST http://127.0.0.1:8080/v2/pipeline "
                "-H 'Content-Type: application/json' "
                "-d '{\"requests\":[{\"type\":\"execute\",\"stmt\":{\"sql\":\"SELECT COUNT(*) FROM events\"}}]}'"
              )
              assert "created" in result or "1" in result, f"COUNT query failed: {result}"

              print("Turso libSQL server health verified (HTTP API, CRUD)")
            '';
          };

          # Dgraph Zero+Alpha VM test: verify distributed graph DB boots and serves DQL.
          # This validates the dgraphengine integration path (DQL queries, mutations).
          dgraphTest = pkgs.testers.runNixOSTest {
            name = "dgraph-health";

            nodes.machine =
              { pkgs, ... }:
              {
                systemd.services.dgraph-zero = {
                  description = "Dgraph Zero (RAFT coordinator)";
                  wantedBy = [ "multi-user.target" ];
                  after = [ "network.target" ];
                  serviceConfig = {
                    # Dgraph 25.x: `zero` has no --idx (raft idx=1 is the
                    # default) and no --postings (that is an Alpha flag);
                    # both crashed the service with "unknown flag".
                    ExecStart = "${pkgs.dgraph}/bin/dgraph zero --my=127.0.0.1:5080 --wal /var/lib/dgraph-zero/w";
                    StateDirectory = "dgraph-zero";
                    Restart = "on-failure";
                  };
                };

                systemd.services.dgraph-alpha = {
                  description = "Dgraph Alpha (graph database)";
                  wantedBy = [ "multi-user.target" ];
                  after = [
                    "network.target"
                    "dgraph-zero.service"
                  ];
                  requires = [ "dgraph-zero.service" ];
                  serviceConfig = {
                    ExecStart = "${pkgs.dgraph}/bin/dgraph alpha --my=127.0.0.1:7080 --zero=127.0.0.1:5080 --postings /var/lib/dgraph-alpha/p --wal /var/lib/dgraph-alpha/w --security whitelist=0.0.0.0/0";
                    StateDirectory = "dgraph-alpha";
                    Restart = "on-failure";
                  };
                };

                environment.systemPackages = [ pkgs.curl ];
              };

            testScript = ''
              machine.start()
              machine.wait_for_unit("multi-user.target")

              # Wait for Dgraph Alpha HTTP API to be ready
              machine.wait_until_succeeds("curl -sf http://127.0.0.1:8080/health | grep -q healthy", timeout=60)

              # Mutate: insert a test node
              machine.succeed(
                "curl -sf -X POST http://127.0.0.1:8080/mutate?commitNow=true "
                "-H 'Content-Type: application/rdf' "
                "-d '{ set { _:cqrs <name> \"dgraph-vm-test\" . } }'"
              )

              # Query: verify the node exists
              result = machine.succeed(
                "curl -sf -X POST http://127.0.0.1:8080/query "
                "-H 'Content-Type: application/dql' "
                "-d '{ cqrs(func: has(name)) { name } }'"
              )
              assert "dgraph-vm-test" in result, f"DQL query failed: {result}"

              print("Dgraph health verified (Zero+Alpha, DQL mutate+query)")
            '';
          };

          benchstat = pkgs.buildGoModule {
            pname = "benchstat";
            version = "unstable-2026-06-14";
            src = pkgs.fetchFromGitHub {
              owner = "golang";
              repo = "perf";
              rev = "406019bb8b6893dd1245d31bf511c719619bb5c9";
              hash = "sha256-R0Gu3giMeJKbDNT1LcKCOZTznoc1wGYCxmvt+dA5mhM=";
            };
            subPackages = [ "cmd/benchstat" ];
            vendorHash = "sha256-9y6O/R2fOPYAGjlIZ2lcO1TNiZPj6My3EoPRiiFZu3U=";
          };
        in
        {
          treefmt = {
            projectRootFile = "go.work";
            # The auto-added checks.treefmt runs goimports in a sandbox whose
            # formatters shell out to a go that tries to DOWNLOAD go1.27
            # (network-less sandbox). The patched checks.format below provides
            # the go_1_27 toolchain, so the format gate runs there instead.
            flakeCheck = false;
            settings.excludes = [
              "**/testdata/golden/**"
              # Generated by `templ generate` (pinned CLI v0.3.1020) —
              # gofumpt/goimports would fight the generator's output.
              "**/*_templ.go"
              # Go 1.27 generic methods (e.g. (*SchemaSet).Event[T]) compile
              # with the go1.27 toolchain but fail to PARSE in gofumpt/
              # goimports/golines ("method must have no type parameters"),
              # breaking every nix-fmt/BuildFlow format run. Verified
              # 2026-10-10: gofumpt v0.12.0 is upstream latest. Drop this
              # exclude when formatter releases with generic-methods support land.
              "system/v4/schema_declarations.go"
            ];
            programs = {
              gofumpt.enable = true;
              goimports.enable = true;
              golines.enable = true;
              nixfmt.enable = true;
            };
            # Align goimports with gci's prefix(github.com/larsartmann/go-cqrs-lite)
            # section so both tools produce the same 3-group import layout.
            settings.formatter.goimports.options = [
              "-local"
              "github.com/larsartmann/go-cqrs-lite"
            ];
            # Unify golines' max line length with golangci-lint's
            # formatters.golines max-len: 120 (see .golangci.yml). treefmt's
            # golines defaults to 100, so any 101-120 col line got split by
            # `nix fmt` while golangci considered it formatted — the
            # nolint-detachment formatter war documented in TODO_LIST:294
            # (burned 5 lint/fmt rounds on 2026-11-04/05). Cured 2026-11-05.
            settings.formatter.golines.options = [ "--max-len=120" ];
          };

          devShells.default = pkgs.mkShellNoCC {
            packages = [
              goPkg
              pkgs.golangci-lint
              pkgs.gotools
              pkgs.trash-cli
              pkgs.gosec
              pkgs.go-arch-lint
              pkgs.govulncheck
              pkgs.go-licenses
              pkgs.dprint
              pkgs.vulnix
              pkgs.gitleaks
              pkgs.gcc
              pkgs.redis
              pkgs.nats-server
              pkgs.postgresql
              pkgs.mariadb.client
              pkgs.tailwindcss_4
              pkgs.actionlint
              pkgs.shfmt # flake.lock-pinned; the drift job runs this same binary (CI-form arbiter), shadows ~/.local/bin/shfmt 3.13.1
              templPkg
            ];

            GOWORK = "off";
            GOFLAGS = tagFlags;

            shellHook = ''
              echo "go-cqrs-lite dev shell — $(go version)"
              # Bootstrap pre-commit gating on fresh clones: point hooksPath at
              # the tracked .githooks directory and install the canonical hook
              # when missing. Without this, every new clone starts with
              # silently-dead pre-commit gating (TODO hardening batch, 8b).
              if [ -f scripts/pre-commit.sh ] && [ ! -x .githooks/pre-commit ]; then
                git config core.hooksPath .githooks
                mkdir -p .githooks
                cp scripts/pre-commit.sh .githooks/pre-commit
                chmod +x .githooks/pre-commit
                echo "pre-commit hook installed (.githooks/pre-commit, hooksPath set)"
              fi
              # Make the Crush skill globally available so AI assistants trigger it
              # from any consumer project, not just inside this repo. Point at THIS
              # working checkout — NEVER ''${self}, which is the frozen /nix/store
              # copy: repointing the global link at a store snapshot is exactly the
              # 2026-09 stale-skill incident (19 days of frozen content). Only
              # touch the link when a real checkout is present.
              if [ -d "''${HOME:-}/.config/crush/skills" ] && [ -d "$PWD/.agents/skills/go-cqrs-lite" ]; then
                ln -sfn "$PWD/.agents/skills/go-cqrs-lite" "$HOME/.config/crush/skills/go-cqrs-lite"
              fi

              # Non-interactive auth for private LarsArtmann Go modules.
              # GOWORK=off (above) forces every internal module to be fetched from
              # VCS as a consumer would. GOPRIVATE makes Go bypass the public proxy
              # and clone over HTTPS, which fails without a display/keyring
              # ("could not read Username … terminal prompts disabled"). Redirecting
              # HTTPS to SSH lets the fetch use the user's key with no credential
              # helper. Without this, govalid / go mod download / vulncheck break on
              # any untagged pseudo-version that isn't already in the module cache.
              # See AGENTS.md → "Private Go module auth".
              export GIT_CONFIG_COUNT=2
              export GIT_CONFIG_KEY_0="url.git@github.com:LarsArtmann/.insteadOf"
              export GIT_CONFIG_VALUE_0="https://github.com/larsartmann/"
              export GIT_CONFIG_KEY_1="url.git@github.com:LarsArtmann/.insteadOf"
              export GIT_CONFIG_VALUE_1="https://github.com/LarsArtmann/"
            '';
          };

          checks = {
            build = config.packages.default;
            # ADR-0165 NixOS module evaluation pin (both linux arches from any
            # host — pure evaluation, no VM): rendered DeploymentConfig JSON,
            # postgres provisioning incl. peer-auth wiring, hardenedService.
            cqrs-nixos-eval =
              pkgs.runCommand "cqrs-nixos-eval" { }
                (import ./nix/nixos/eval-test.nix {
                  inherit pkgs;
                  module = import ./nix/nixos/cqrs.nix;
                  defaultModule = import ./nix/nixos/cqrs.nix;
                  tripleFixture = ./system/v4/testdata/standard-instance-triple.json;
                }).script;
            # goimports shells out to `go`; the wrapped formatter would try to
            # DOWNLOAD go1.27 in the network-less sandbox because go.work
            # requires it. Provide the go_1_27 toolchain (DiscordSync flake
            # pattern) — alone: pinning GOTOOLCHAIN/GOFLAGS changes goimports'
            # module resolution and regroups ~200 correctly-formatted files.
            format = (config.treefmt.build.check self).overrideAttrs (old: {
              nativeBuildInputs = (old.nativeBuildInputs or [ ]) ++ [ goPkg ];
            });
            # Fast vendorHash drift checks: force realization of the goModules
            # FODs. If vendorHash doesn't match go.sum, the FOD fails with a
            # clear hash mismatch error — before any Go code compiles.
            vendor-hash-cqrs-lint = pkgs.runCommand "vendor-hash-cqrs-lint" { } ''
              echo "vendor hash verified: ${config.packages.cqrs-lint.goModules}"
              touch $out
            '';
            vendor-hash-md-go-validator = pkgs.runCommand "vendor-hash-md-go-validator" { } ''
              echo "vendor hash verified: ${config.packages.md-go-validator.goModules}"
              touch $out
            '';
            vendor-hash-benchstat = pkgs.runCommand "vendor-hash-benchstat" { } ''
              echo "vendor hash verified: ${benchstat.goModules}"
              touch $out
            '';
          }
          // lib.optionalAttrs pkgs.stdenv.isLinux {
            # NixOS VM tests — hermetic, cached by Nix.
            # Run via: nix flake check (Linux) or nix build .#checks.x86_64-linux.postgres-vm
            postgres-vm = pgServiceTest;
            mysql-vm = mysqlServiceTest;
            # nspawn variant intentionally NOT a check: it needs the uid-range
            # systemd feature (opt-in via scripts/enable-nspawn-support.sh) and
            # failed every `nix flake check`/BuildFlow run on hosts without it.
            # mysql-vm covers the same health test portably; the
            # `nix run .#integration-mysql-nspawn` app (QEMU fallback) remains.
            # DuckDB columnar engine health (embedded, no server needed).
            duckdb-vm = duckdbTest;
            # Turso libSQL server health (remote sync path).
            turso-vm = tursoTest;
            # ADR-0165 NixOS module: rendered config + peer-auth provisioning.
            cqrs-vm = cqrsServiceTest;
            # Dgraph distributed graph DB health (Zero+Alpha, DQL).
            dgraph-vm = dgraphTest;
          };

          packages = {
            # ADR-0165 example binary (consumed by the cqrs-vm NixOS test;
            # buildable standalone since the pre-release replace died with
            # system v4.18.0).
            standard-topology-example = standardTopologyExample;

            # No-op default package so `nix build .` (BuildFlow's full mode) succeeds.
            # This is a Go library with no single binary; real artifacts live in apps.*
            # and are invoked via `nix run .#<app>`. Pattern mirrors cqrs-htmx/flake.nix.
            default = pkgs.stdenvNoCC.mkDerivation {
              pname = "go-cqrs-lite";
              version = self.rev or self.dirtyRev or "dev";

              dontUnpack = true;
              dontConfigure = true;
              dontBuild = true;

              installPhase = ''
                mkdir -p $out
              '';

              meta = with lib; {
                description = "Lightweight CQRS/Event-Sourcing library for Go";
                homepage = "https://github.com/larsartmann/go-cqrs-lite";
                license = licenses.mit;
                maintainers = [
                  {
                    name = "Lars Artmann";
                    github = "LarsArtmann";
                  }
                ];
                platforms = platforms.unix;
              };
            };

            # QEMU VM images for integration/v4 testing (Linux only).
            # Build: nix build .#pg-vm or .#mysql-vm
            # Run:   result/bin/run-nixos-vm
            pg-vm = pgVM;
            mysql-vm = mysqlVM;

            # Domain-aware linter for go-cqrs-lite consumers.
            # Built from cmd/cqrs-lint/v4/ which has its own go.mod (standalone module).
            # Only go-finding is replaced via mkPreparedSource (private repo);
            # all other LarsArtmann deps are public and served by proxy.golang.org.
            cqrs-lint = (pkgs.buildGoModule.override { go = goPkg; }) {
              pname = "cqrs-lint";
              inherit version;

              src = mkCqrsLintSource pkgs;

              vendorHash = "sha256-b7Ye635bEa4C9m3GZhpeLRX5Byuiaw4Q4jUhhDj6E8o=";
              proxyVendor = true;

              subPackages = [ "." ];

              ldflags = [
                "-s"
                "-w"
                "-X main.commitHash=${builtins.substring 0 7 (self.rev or self.dirtyRev or "dev")}"
                "-X main.buildDate=${self.lastModifiedDate or "unknown"}"
              ];

              env = {
                CGO_ENABLED = "0";
                GOWORK = "off";
              };

              # buildGoModule does not allow GOEXPERIMENT in env; none is
              # needed since Go 1.27 graduated encoding/json/v2.
              preBuild = ''
                export HOME=$TMPDIR
                go mod tidy
              '';

              doCheck = false;

              meta = with lib; {
                description = "Domain-aware linter for go-cqrs-lite consumers";
                license = licenses.mit;
                maintainers = [
                  {
                    name = "Lars Artmann";
                    github = "LarsArtmann";
                  }
                ];
                mainProgram = "cqrs-lint";
                platforms = platforms.unix;
              };
            };

            # The sibling CLIs under cmd/<name>/v4, each a standalone module
            # built like cqrs-lint. SystemNix installs all four.
            cqrs-gen =
              mkCli pkgs "cqrs-gen" "Code generator for go-cqrs-lite consumers"
                "sha256-+vROm6zIS8RGxhJMvANmv6qO9MBnDvJl9XK2K5G2w+w=";
            cqrs-upgrade =
              mkCli pkgs "cqrs-upgrade" "Dependency upgrader for go-cqrs-lite consumers"
                "sha256-h1cKV4VLZ5YiqW1G71pWkvzo+yFZRtS4ZtIunK2JXCw=";
            cqrs-bench =
              mkCli pkgs "cqrs-bench" "Benchmark harness for go-cqrs-lite engines"
                "sha256-Am8g+M3YCYkLXiRRvv0W0Aiz4ULwnbXFq6ZZqvxMJpY=";

            # Docs gate binary: validates ```go fences in Markdown/MDX.
            # Built from the md-go-validator flake=false input via the shared
            # mkPreparedSource machinery (NOT the tool's own flake — its
            # go-finding input is git+ssh, unfetchable in CI sandboxes).
            # Consumed by the check-md-go app + scripts/check-md-go.sh.
            md-go-validator = (pkgs.buildGoModule.override { go = goPkg; }) {
              pname = "md-go-validator";
              # Stamp the PINNED SOURCE rev, not this flake's rev: a dirty
              # tree made `inherit version` claim "dev" forever, and the
              # binary's --version must identify the md-go-validator commit
              # that validated the docs (T12 fix, 2026-09-22).
              version = md-go-validator.shortRev or (md-go-validator.rev or "unknown");

              src = mkMdGoValidatorSource pkgs;

              # Re-pinned 2026-10-24: md-go-validator input moved on master
              # again (same class as the 2026-09-29/10-04/10-11/10-13/10-17 shifts).
              vendorHash = "sha256-mfj8db/GFdJW1L35gOcmf+Ihl6hMnkw+gWjo6FfGEpA=";
              proxyVendor = true;

              subPackages = [ "cmd/md-go-validator" ];

              ldflags = [
                "-s"
                "-w"
                "-X main.version=${md-go-validator.rev or "unknown"}"
              ];

              env = {
                CGO_ENABLED = "0";
                GOWORK = "off";
              };

              preBuild = ''
                export HOME=$TMPDIR
                go mod tidy
              '';

              doCheck = false;

              meta = with lib; {
                description = "Validates go code blocks embedded in Markdown/MDX docs";
                license = licenses.mit;
                maintainers = [
                  {
                    name = "Lars Artmann";
                    github = "LarsArtmann";
                  }
                ];
                mainProgram = "md-go-validator";
                platforms = platforms.unix;
              };
            };

            # Semantic clone detector powering #check-duplication. Public
            # repo: fetchFromGitHub + proxy.golang.org, no mkPreparedSource
            # machinery needed. Pinned: the gate must be reproducible and
            # its directive semantics stable.
            art-dupl = (pkgs.buildGoModule.override { go = goPkg; }) {
              pname = "art-dupl";
              version = "0.7.0";

              src = pkgs.fetchFromGitHub {
                owner = "LarsArtmann";
                repo = "art-dupl";
                rev = "v0.7.0";
                hash = "sha256-KOjiTspiVFweUiSYPCPb+Lnk+sqymnfIyujxduk9tOY=";
              };

              vendorHash = "sha256-C/CUJ5zWvHDQrgw658LinO80HOWQ2EQQRt8YG7KmkVE=";
              proxyVendor = true;

              env = {
                CGO_ENABLED = "0";
                GOWORK = "off";
              };

              doCheck = false;

              meta = with lib; {
                description = "Semantic Go clone detector";
                license = licenses.mit;
                maintainers = [
                  {
                    name = "Lars Artmann";
                    github = "LarsArtmann";
                  }
                ];
                mainProgram = "art-dupl";
                platforms = platforms.unix;
              };
            };
          };

          apps = {
            # SOAK_SKIP_BOLT: the bbolt AutoCRUD soak measures 8-20 minutes
            # (27 minutes observed 2026-10-27 on a loaded host) and, running in
            # the same `go test` invocation, starves every OTHER package — that
            # run produced two load-induced failures elsewhere (benchkit's
            # journey budget and a lease-expiry probe). Soaks belong to
            # #soak-weekly, which is where they actually get executed; this app
            # is the per-push truth and must stay representative of normal load.
            test = mkApp "test" goModules ''
              export CGO_ENABLED=1 SOAK_SKIP_BOLT=1
              export GT_LABEL=test GT_TIMEOUT=30m GT_PATHS="${modulePaths}" GT_TAGS="${builtins.concatStringsSep "," goTags}"
              ${pkgs.bash}/bin/bash "$PWD/scripts/go-test-shuffled.sh" "$@"
            '';

            test-race = mkApp "test-race" goModules ''
              export CGO_ENABLED=1 SOAK_SKIP_BOLT=1
              export GT_LABEL=test-race GT_RACE=1 GT_TIMEOUT=30m GT_PATHS="${modulePaths}" GT_TAGS="${builtins.concatStringsSep "," goTags}"
              ${pkgs.bash}/bin/bash "$PWD/scripts/go-test-shuffled.sh" "$@"
            '';

            # Replay one recorded shuffle order (see build/shuffle-seeds.log).
            rerun-shuffle-seed = mkApp "rerun-shuffle-seed" goModules ''
              export CGO_ENABLED=1 GT_PATHS="${modulePaths}" GT_TAGS="${builtins.concatStringsSep "," goTags}"
              ${pkgs.bash}/bin/bash "$PWD/scripts/rerun-shuffle-seed.sh" "$@"
            '';

            # Weekly heavy soaks (weekly-soaks.yml): the AutoCRUD soaks that
            # #verify and #test skip by design (SOAK_SKIP_BOLT, -short) because
            # one of them alone can exceed a verify attempt's budget. Embedded
            # engines only; Dgraph's soak needs the ephemeral harness and is a
            # separate step.
            soak-weekly = mkApp "soak-weekly" goModules ''
              export CGO_ENABLED=1 GT_TIMEOUT=40m
              export GT_LABEL=soak-weekly GT_PATHS="./metaengine/bboltengine/v4/... ./metaengine/duckdbengine/v4/..."
              ${pkgs.bash}/bin/bash "$PWD/scripts/go-test-shuffled.sh" -run 'TestSoak' "$@"
            '';

            # Repeat/parallelism leg: order-dependent and shared-state bugs
            # surface as -count>1 or -cpu=1,4, not as a single shuffled pass.
            # Runs nightly (nightly-gates.yml), not on every push.
            test-repeat = mkApp "test-repeat" goModules ''
              export CGO_ENABLED=1
              export GT_LABEL=test-repeat GT_TIMEOUT=20m GT_COUNT="''${GT_COUNT:-5}" GT_CPU="''${GT_CPU:-1,4}"
              export GT_PATHS="${builtins.concatStringsSep " " repeatModules}"
              ${pkgs.bash}/bin/bash "$PWD/scripts/go-test-shuffled.sh" "$@"
            '';

            build = mkApp "build" goModules ''
              ${goPkg}/bin/go build ${tagFlags} ${allPaths} "$@"
            '';

            vet = mkApp "vet" goModules ''
              export CGO_ENABLED=1
              ${goPkg}/bin/go vet ${tagFlags} ${modulePaths} "$@"
            '';

            lint = mkApp "lint" [ goPkg pkgs.golangci-lint pkgs.gcc ] ''
              export CGO_ENABLED=1
              configFile="$PWD/.golangci.yml"
              failed=0
              failedMods=""
              total=0
              for mod in ${builtins.concatStringsSep " " lintModules}; do
                total=$((total + 1))
                echo "==> Linting $mod"
                if (cd "$mod" && ${pkgs.golangci-lint}/bin/golangci-lint run --config "$configFile" ./...); then
                  :
                else
                  failed=1
                  failedMods="$failedMods $mod"
                fi
              done
              if [ "$failed" -eq 0 ]; then
                echo "✅ Lint: $total/$total modules clean"
              else
                echo "❌ Lint: findings in:$failedMods"
              fi
              exit "$failed"
            '';

            coverage = mkApp "coverage" goModules ''
              export CGO_ENABLED=1
              ${goPkg}/bin/go test ${tagFlags} ${modulePaths} -coverprofile=coverage.out -covermode=atomic "$@"
              ${goPkg}/bin/go tool cover -func=coverage.out
            '';

            bench = mkApp "bench" goModules ''
              export CGO_ENABLED=1
              ${goPkg}/bin/go test ${tagFlags} ${modulePaths} -bench=. -benchmem -count=1 -timeout=30m "$@"
            '';

            check-layers = mkApp "check-layers" [ goPkg pkgs.bash ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-module-layers.sh"
            '';

            check-isolation = mkApp "check-isolation" [ goPkg pkgs.bash ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-module-isolation.sh"
            '';

            check-doc-stubs = mkApp "check-doc-stubs" [ pkgs.findutils pkgs.gnugrep ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-doc-stubs.sh"
            '';

            # Fleet-libs audit artifacts: citation sweep (docs/review/libs
            # path:line cites vs consumer + sibling checkouts — LOCAL gate,
            # the siblings are ~/projects checkouts CI does not have) plus
            # index↔report link integrity. Self-test: --self-test.
            check-libreports = mkApp "check-libreports" [ pkgs.python3 pkgs.gnugrep ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-libreports.sh" "''${1:-}"
            '';

            check-turso-version =
              mkApp "check-turso-version" [ pkgs.bash pkgs.findutils pkgs.gnugrep pkgs.gnused ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-turso-version.sh"
                '';

            check-arch = mkApp "check-arch" [ goPkg pkgs.bash pkgs.go-arch-lint pkgs.findutils pkgs.gnugrep ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-arch.sh"
            '';

            check-coverage =
              mkApp "check-coverage" [ goPkg pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.gnused ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-coverage.sh" "$@"
                '';

            check-untested-exports =
              mkApp "check-untested-exports" [ pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.findutils ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-untested-exports.sh" "$@"
                '';

            check-test-sleeps =
              mkApp "check-test-sleeps" [ pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.findutils ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-test-sleeps.sh" "$@"
                '';

            check-test-skips =
              mkApp "check-test-skips" [ pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.findutils ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-test-skips.sh" "$@"
                '';

            # Per-package wall-clock budgets from a `go test -json` stream
            # (produced by GT_JSON=1 nix run .#test). Catches a package that
            # changed CLASS (seconds to minutes), not a 20% wobble.
            check-test-runtime =
              mkApp "check-test-runtime"
                [ pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.gnused pkgs.findutils ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-test-runtime.sh" "$@"
                '';

            # The test matrix must be COMPLETE, never curated: #test/#test-race
            # GT_PATHS still derive from testModules, lint covers the same set,
            # and every repeat module still exists.
            check-test-matrix =
              mkApp "check-test-matrix"
                [ pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.gnused pkgs.findutils ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-test-matrix.sh" "$@"
                '';

            # Ratchet: a NEW documented error code must be named by a test.
            # The 540-code historical tail is frozen, shrink-only.
            check-error-taxonomy-tests =
              mkApp "check-error-taxonomy-tests"
                [ pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.findutils ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-error-taxonomy-tests.sh" "$@"
                '';

            check-systemscenario-adoption =
              mkApp "check-systemscenario-adoption"
                [ pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.findutils pkgs.gnused ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-systemscenario-adoption.sh" "$@"
                '';

            fuzz-rotation =
              mkApp "fuzz-rotation" [ goPkg pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep pkgs.gnused ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/fuzz-rotation.sh" "$@"
                '';

            check-depguard = mkApp "check-depguard" [ pkgs.bash pkgs.findutils pkgs.gnugrep ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-depguard.sh"
            '';

            # check-upgrade-dogfood: the self-upgrade CI dogfood (nightly
            # sentinel, not per-push — the workspace-wide run resolves every
            # sibling pin from the module proxy, ~5 min network-bound).
            # Double duty: (1) v5-readiness gate — --strict fails on ANY
            # v5-removed API usage in the repo's own 84 modules; (2) the
            # upgrade tool exercises its full pipeline (walk, pin collection,
            # proxy resolution, V007 scan) against real modules every night.
            # --dry-run so the run can never mutate go.mods.
            check-upgrade-dogfood = mkApp "check-upgrade-dogfood" [ goPkg pkgs.bash ] ''
              ${pkgs.bash}/bin/bash -c 'set -euo pipefail; go run ./cmd/cqrs-upgrade/v4 --workspace --dry-run --strict .'
            '';

            # check-release-scripts: smoke tests for the release tooling
            # (tag-release.sh + batch-release.sh) against throwaway fixture
            # repos — the issue-#20 guards, the standalone-build gate, and
            # exact tree restore — plus the calibration-gate fault-injection
            # self-test (planted loadavg fixtures, FAIL-message golden).
            # These tests are how the tagger's binary-pollution bug class
            # stays fixed: run in CI, not ad hoc.
            check-release-scripts =
              mkApp "check-release-scripts"
                [
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.findutils
                  pkgs.gawk
                  pkgs.git
                  pkgs.gnugrep
                  pkgs.gnused
                  pkgs.python3
                  goPkg
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/test-tag-release.sh"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/test-batch-release.sh"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/test-check-retracts-shipped.sh"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/test-pin-sweep.sh"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/test-calibration-drift.sh"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-md-go.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/calibration-gate.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-golangci-hash.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-go-version.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/quiet-window-run.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/nightly-bench.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/nightly-lint.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/test-benchmark-regression.sh"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/verify-chain.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/test-calibration-freeze.sh"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-buildcache-capacity.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-cqrs-lint-cli.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/census-lint-configs.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-hook-sync.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-changelog-coverage.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/probe-proxy-tags.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-tag-lag.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-modsums.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-nix-hashes.sh" --self-test
                  ${pkgs.bash}/bin/bash "$PWD/scripts/erraudit-sweep.sh" --self-test
                  CALIB_GATE_LOADAVG_FILE="$(mktemp)" CI=false ${pkgs.bash}/bin/bash -c 'printf "40.0 55.0 1.0 1/1 1\n" > "$CALIB_GATE_LOADAVG_FILE"; bash "$PWD/scripts/verify-load-guard.sh" >/dev/null 2>&1; rc=$?; if [ "$rc" -ne 12 ]; then echo "verify-load-guard self-test: loud load must refuse with rc=12, got $rc" >&2; exit 1; fi'
                '';

            # check-tag-audit: fail on NEW path-vs-tag violations (proxy-
            # invisible tags, the issue-#20 class); known dead-path history
            # is baselined. CI leg in the lint-scripts job (fetch-depth 0).
            check-tag-audit =
              mkApp "check-tag-audit"
                [
                  pkgs.bash
                  pkgs.git
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/tag-release.sh" --audit --baseline "$PWD/scripts/audit-tag-baseline.txt"
                '';

            # check-tag-lag: per-train "newest tag vs master" report and gate
            # (GitHub #210: tags 2 to 9 weeks behind master). A report by
            # default; a gate through `--`: `nix run .#check-tag-lag -- --fail-over 10`
            # exits 1 per train with more than 10 module commits since its newest
            # tag. Needs the full history (refuses a shallow clone). The nightly
            # runs the report-only leg; #check-release-scripts runs its self-test.
            check-tag-lag =
              mkApp "check-tag-lag"
                [
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.findutils
                  pkgs.gawk
                  pkgs.git
                  pkgs.gnugrep
                  pkgs.gnused
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-tag-lag.sh" "$@"
                '';

            # check-error-taxonomy: drift gate between docs/error-taxonomy.md
            # module tables and the errorfamily call sites that actually mint
            # the codes (the watermill-table-lied incident class, 02-47 §e3).
            check-error-taxonomy =
              mkApp "check-error-taxonomy" [ pkgs.bash pkgs.ripgrep pkgs.gawk pkgs.coreutils pkgs.gnused pkgs.jq ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-error-taxonomy.sh"
                '';

            # check-schema-compat: turns docs/SCHEMA-COMPATIBILITY.md into a
            # build failure. `check` blocks a breaking payload change whose
            # message version did not move; `validate` runs the cross-resource
            # invariants no other function owns. Consumers point it at their own
            # catalog/v4 + committed baseline; this repo runs its --self-test.
            check-schema-compat = mkApp "check-schema-compat" [ goPkg pkgs.bash ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-schema-compat.sh" "$@"
            '';

            # calibration-drift: live-latency calibration baseline write/compare
            # (the nightly artifact loop; load-gated by calibration-gate.sh).
            calibration-drift = mkApp "calibration-drift" [ goPkg pkgs.bash pkgs.git ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/calibration-drift.sh" "$@"
            '';

            # check-go-version: loud toolchain gate (W3 Q4 ruling) — the
            # go.work contract vs the selected toolchain, with the
            # GOTOOLCHAIN=auto remedy. Cheap enough to run in the verify head
            # and nightly; carries a stub-binary self-test.
            check-go-version = mkApp "check-go-version" [ goPkg pkgs.bash ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-go-version.sh" "$@"
            '';

            # check-lint-config: validate the lint configuration itself.
            # golangci-lint config verify catches schema drift after version
            # bumps; check-depguard keeps the allow-list honest against go.mod;
            # check-formatters pins formatters.enable so a config reformat
            # cannot silently resurrect gci (the treefmt-vs-golangci fight).
            check-lint-config =
              mkApp "check-lint-config"
                [
                  goPkg
                  pkgs.golangci-lint
                  pkgs.actionlint
                  pkgs.bash
                  pkgs.findutils
                  pkgs.gnugrep
                  pkgs.jq
                  pkgs.coreutils
                ]
                ''
                  echo "==> golangci-lint config verify"
                  ${pkgs.golangci-lint}/bin/golangci-lint config verify --config "$PWD/.golangci.yml"
                  echo "==> .golangci.yml hash golden (corruption tripwire)"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-golangci-hash.sh"
                  echo "==> depguard allow-list vs go.mod"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-depguard.sh"
                  echo "==> formatters.enable pin (treefmt owns grouping)"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-formatters.sh"
                  echo "==> linter names known to golangci (rename tripwire)"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-linter-names.sh"
                  echo "==> exhaustruct_v5 canary (ignore-pattern semantics)"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/test-exhaustruct-canary.sh"
                  echo "==> linter-settings canaries (cyclop/errcheck drop tripwire)"
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-lint-settings.sh"
                  echo "==> actionlint (workflow yaml — duplicate keys die here, not in a 0-second CI run)"
                  ${pkgs.actionlint}/bin/actionlint "$PWD"/.github/workflows/*.yml
                '';

            # check-templ: templ codegen-drift gate — fails when a *_templ.go
            # no longer matches its .templ source. Runs the TAG-PINNED templ
            # generator (templPkg, v0.3.1100 — see the templ input); the
            # nixpkgs templ emits pre-1100 code and must not gate this tree.
            check-templ = mkApp "check-templ" [ templPkg goPkg pkgs.bash pkgs.findutils pkgs.gnugrep ] ''
              echo "==> templ codegen drift (catalog/docserver)"
              cd catalog/v4/docserver
              ${templPkg}/bin/templ generate -check -log-level error
              cd "$OLDPWD"
              echo "==> templ FileName cwd tripwire"
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-templ-paths.sh"
            '';

            # check-bench-gate: fixture tests for the benchmark regression
            # gate — pins median computation, the save-after-compare
            # ordering, threshold behavior, and the noise/load gates
            # without running benchmarks.
            check-bench-gate = mkApp "check-bench-gate" [ pkgs.bash pkgs.jq ] ''
              echo "==> benchmark regression gate fixture tests"
              ${pkgs.bash}/bin/bash "$PWD/scripts/test-benchmark-regression.sh"
            '';

            # pin-sweep: bump every sibling go.mod pin to the latest published
            # tag, refresh the cqrs-lint goldens that pin the version set, and
            # verify changed modules standalone (tidy + build + test-compile).
            # `--check` mode is the CI staleness gate (no go toolchain needed).
            pin-sweep =
              mkApp "pin-sweep" [ goPkg pkgs.git pkgs.bash pkgs.coreutils pkgs.findutils pkgs.gnugrep ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/pin-sweep.sh" "$@"
                '';

            # check-eventcatalog: render-validation of the EventCatalog
            # exporter output — generates a fixture catalog, npm-installs
            # @eventcatalog/core (NETWORK required, pinned by the exporter's
            # generated package.json), runs `eventcatalog build`, and fails
            # on build errors or unresolved content references. Replaces the
            # manual /tmp/ec-validate flow.
            check-eventcatalog = mkApp "check-eventcatalog" [ goPkg pkgs.nodejs pkgs.bash ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-eventcatalog.sh"
            '';

            # check-architecture-reference: render-validate the catalog/v4/architecture
            # self-contained HTML export outside the go test process — renders a
            # fixture catalog/v4 and asserts self-containment, anchor integrity and
            # section coverage. --self-test fault-injects corruptions.
            check-architecture-reference = mkApp "check-architecture-reference" [ goPkg pkgs.bash ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-architecture-reference.sh"
            '';

            # check-csp: browser validation of the docserver CSP policy —
            # runs the real embedded Scalar/AsyncAPI bundles under headless
            # Chromium with CSP enabled and fails on any CSP refusal or
            # missing bundle fetch.
            check-csp = mkApp "check-csp" [ goPkg pkgs.chromium pkgs.bash ] ''
              export CQRS_BROWSER=${pkgs.chromium}/bin/chromium
              cd catalog/v4
              GOWORK=off go test -run TestCSPBrowser -count=1 -v ./docserver/
            '';

            # verify-module: scoped verification for ONE module — build, vet,
            # test, race, and lint under GOWORK=off (the consumer
            # perspective). Usage:
            #   nix run .#verify-module -- <module-path> [extra go test flags...]
            verify-module = mkApp "verify-module" [ goPkg pkgs.golangci-lint pkgs.bash ] ''
              if [[ $# -lt 1 ]]; then
                echo "usage: nix run .#verify-module -- <module-path> [extra go test flags...]" >&2
                exit 1
              fi
              root="$PWD"
              mod="$1"
              shift
              cd "$mod"
              export CGO_ENABLED=1 GOWORK=off
              echo "=== Build ($mod) ===" && ${goPkg}/bin/go build ./... \
                && echo "=== Vet ===" && ${goPkg}/bin/go vet ./... \
                && echo "=== Test ===" && ${goPkg}/bin/go test ./... -count=1 -timeout=10m "$@" \
                && echo "=== Race ===" && ${goPkg}/bin/go test ./... -race -count=1 -timeout=12m "$@" \
                && echo "=== Lint ===" && ${pkgs.golangci-lint}/bin/golangci-lint run --config "$root/.golangci.yml" ./... \
                && echo "✅ $mod verified"
            '';

            # verify-ci: mirror the GitHub Actions per-module job locally —
            # every module built AND tested under GOWORK=off (consumer
            # perspective). Catches replace-directive and pin drift that the
            # workspace mode of #verify masks.
            verify-ci = mkApp "verify-ci" [ goPkg pkgs.bash pkgs.gcc ] ''
              export CGO_ENABLED=1
              # Go version contract first (W0 tail (c)): a stale toolchain
              # invalidates everything after it — fail before building.
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-go-version.sh" || exit 1
              failed=0
              for mod in ${builtins.concatStringsSep " " testModules}; do
                echo "==> $mod"
                (
                  cd "$mod"
                  GOWORK=off ${goPkg}/bin/go build ./... \
                    && GOWORK=off ${goPkg}/bin/go test ./... -count=1 -timeout=15m
                ) || failed=1
              done
              if [ "$failed" -ne 0 ]; then
                echo "❌ verify-ci failed (see module above)"
                exit 1
              fi
              echo "✅ verify-ci passed (GOWORK=off per-module build+test)"
            '';

            # test-examples: run every example's test suite GOWORK=off
            # (consumer perspective, published pins). Examples are NOT test
            # modules — CI builds them only; this is their test leg (all six
            # carry suites since scheduler-otel-status gained its claim-flow
            # suite 2026-09-22; DB-backed legs skip without their env vars).
            #
            test-examples = mkApp "test-examples" [ goPkg pkgs.bash pkgs.gcc ] ''
              export CGO_ENABLED=1
              failed=0
              for ex in ${builtins.concatStringsSep " " exampleModules}; do
                echo "==> $ex"
                (
                  cd "$ex"
                  GOWORK=off ${goPkg}/bin/go build ./... || exit 1
                  GOWORK=off ${goPkg}/bin/go test ./... -count=1 -timeout=10m
                ) || failed=1
              done
              if [ "$failed" -ne 0 ]; then
                echo "❌ test-examples failed (see example above)"
                exit 1
              fi
              echo "✅ test-examples passed (GOWORK=off per-example build+test)"
            '';

            # lint-module: per-task lint gate for ONE module —
            #   nix run .#lint-module -- metaengine/pgengine/v4
            #   nix run .#lint-module -- scheduling/sqlstore/v4 integration/v4
            # (optional 2nd arg: extra build tags, e.g. `integration`, so
            # *_integration_test.go files are type-checked and linted too —
            # the official gate used to miss findings hidden behind the tag).
            # Runs the same GOWORK=off golangci-lint invocation the AGENTS
            # per-task gate rule prescribes, without the manual env dance.
            lint-module = mkApp "lint-module" [ goPkg pkgs.golangci-lint pkgs.bash ] ''
              mod="''${1:-}"
              extraTags="''${2:-}"
              if [ -z "$mod" ] || [ ! -f "$mod/go.mod" ]; then
                echo "usage: nix run .#lint-module -- <module-dir-with-go.mod> [extra-build-tags]"
                exit 1
              fi
              cd "$mod"
              if [ -n "''${extraTags}" ]; then
                exec ${pkgs.golangci-lint}/bin/golangci-lint run                 --build-tags "''${extraTags}" ./...
              fi
              exec ${pkgs.golangci-lint}/bin/golangci-lint run                 ./...
            '';

            # lint-scope: the CHANGED-SET lint gate — same per-module
            # invocation and ✅/❌ summary as #lint, over only the modules
            # named in GT_LINT_MODULES, so a task window that touched three
            # modules does not wait behind the ~98-module sweep:
            #   GT_LINT_MODULES="metaengine/v4 metaengine/sqliteengine/v4" nix run .#lint-scope
            # Self-test: nix run .#lint-scope -- --self-test (fixture modules
            # + failure-summary shape; scripts/lint-scope.sh owns the loop).
            lint-scope = mkApp "lint-scope" [ goPkg pkgs.golangci-lint pkgs.bash pkgs.coreutils ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/lint-scope.sh" "$@"
            '';

            # load-sweep: run timing-assertion tests under deliberate CPU load
            # BEFORE #verify — front-loads discovery of load-sensitive flakes
            # (the 12:39 session burned two ~20min gate cycles on these).
            load-sweep = mkApp "load-sweep" [ goPkg pkgs.bash pkgs.coreutils ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/load-sweep.sh" "$@"
            '';

            # can-run-composed-gate: one-shot (or --wait-loop) precondition assert
            # for the composed #verify / integration tiers — load ceiling, no
            # release procs in flight, tree stable. The retry recipe printed by
            # scripts/verify-load-guard.sh names this app, so it must exist.
            can-run-composed-gate =
              mkApp "can-run-composed-gate" [ pkgs.bash pkgs.coreutils pkgs.git pkgs.procps ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/can-run-composed-gate.sh" "$@"
                '';

            # quiet-window-run: wait for a load1/load5 quiet window, then run
            # a load-sensitive command with a bounded retry budget (e.g. the
            # benchmark gate, calibration campaigns). Self-test: --self-test.
            quiet-window-run = mkApp "quiet-window-run" [ pkgs.bash pkgs.coreutils ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/quiet-window-run.sh" "$@"
            '';

            # nightly-bench: verification vs the committed baseline inside a
            # quiet window (systemd user timer in scripts/nightly/, or manual).
            nightly-bench = mkApp "nightly-bench" [ pkgs.bash pkgs.coreutils pkgs.git ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/nightly-bench.sh" "$@"
            '';

            # Rebuild catalog/docserver/static/docs-ui.css from docs-ui.src.css
            # + templ-components module sources (pinned tailwindcss v4).
            build-docserver-css =
              mkApp "build-docserver-css" [ goPkg pkgs.tailwindcss_4 pkgs.gnused pkgs.diffutils ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/build-docserver-css.sh" "$@"
                '';

            check-docserver-css =
              mkApp "check-docserver-css" [ goPkg pkgs.tailwindcss_4 pkgs.gnused pkgs.diffutils ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/build-docserver-css.sh" --check
                '';

            check-rule-count = mkApp "check-rule-count" [ goPkg pkgs.bash ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-rule-count.sh" "$@"
            '';

            check-file-size = mkApp "check-file-size" [ pkgs.bash pkgs.findutils ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-file-size.sh" "$@"
            '';

            # Per-package API-surface ratchet (2026-10-24 architecture review
            # finding #1: metaengine/v4 held 829 exported symbols and 167 files in
            # ONE package = 13% of the library API in a single namespace; the
            # 350-line file ratchet bounded files, never packages). Policy and
            # --self-test cases: scripts/check-package-surface.sh.
            check-package-surface =
              mkApp "check-package-surface"
                [
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.gawk
                  pkgs.gnused
                  pkgs.gnugrep
                  pkgs.findutils
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-package-surface.sh" "$@"
                '';

            # Production import-cycle gate, package granularity (test-only edges
            # excluded by construction). Makes the review's "0 production
            # cycles" number a maintained invariant instead of a snapshot.
            check-cycles = mkApp "check-cycles" [ goPkg pkgs.bash pkgs.coreutils pkgs.gawk pkgs.gnugrep ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-cycles.sh" "$@"
            '';

            # Security scan over the core module trees (CI parity). gosec is
            # rebuilt with the go1.27 builder on purpose: the stock nixpkgs
            # binary is compiled with an older toolchain whose importer cannot
            # read go1.27 export data, so generics-heavy deps (otter/v2,
            # failsafe-go) fail type-checking and exit non-zero even with zero
            # findings (2026-11-04). go_1_27 + GOTOOLCHAIN=local (set inside
            # the script) keep writer and reader on the same toolchain line.
            check-gosec =
              mkApp "check-gosec"
                [
                  (pkgs.gosec.override { buildGoModule = pkgs.buildGo127Module; })
                  goPkg
                  pkgs.bash
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-gosec.sh" "$@"
                '';

            # Reproducible architecture measurements (markdown / JSON / --write
            # snapshot into docs/evidence/): module + package counts, production
            # import edges, fan-in/out, instability, LOC split, API concentration.
            # Not a gate: it is the measurement layer every review and gate cites,
            # composed from check-cycles + check-package-surface so runs cannot
            # disagree with the gates.
            arch-metrics =
              mkApp "arch-metrics"
                [
                  goPkg
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.gawk
                  pkgs.gnugrep
                  pkgs.findutils
                  pkgs.diffutils
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/arch-metrics" "$@"
                '';

            # Placeholder-hash tripwire for flake.nix (2026-10-23 incident:
            # an auto-configure pass rewrote every pinned hash to the all-zero
            # placeholder and only a realised derivation noticed).
            check-nix-hashes = mkApp "check-nix-hashes" [ pkgs.bash pkgs.findutils pkgs.gnugrep ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-nix-hashes.sh" "$@"
            '';

            # check-md-go: docs gate — every live ```go fence must parse or
            # carry // skip-validate; frozen history is baselined. See
            # scripts/check-md-go.sh for the policy and --update-baseline.
            check-md-go =
              mkApp "check-md-go"
                [
                  pkgs.bash
                  pkgs.git
                  pkgs.coreutils
                  pkgs.gnugrep
                  config.packages.md-go-validator
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-md-go.sh" "$@"
                '';

            # check-cue-config: pin system/v4/config.cue against the Go
            # DeploymentConfig surface (ADR-0165) — cue vet + golden preset
            # eval + bidirectional koanf-tag drift. --self-test for the
            # fixture mutations.
            check-cue-config =
              mkApp "check-cue-config"
                [
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.gnugrep
                  pkgs.gnused
                  pkgs.gawk
                  pkgs.diffutils
                  pkgs.jq
                  pkgs.ripgrep
                  pkgs.cue
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-cue-config.sh" "$@"
                '';

            # check-adr-numbering: ADR numbering integrity — duplicate
            # numbers (INCLUDING untracked parallel-session files — the
            # 2026-10-10 double-0155 collision class), index lockstep
            # (row-per-file, title == H1), non-conforming filenames; warns
            # on undocumented numbering gaps. --self-test for the fixture
            # mutations.
            check-adr-numbering =
              mkApp "check-adr-numbering"
                [
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.gnused
                  pkgs.gnugrep
                  pkgs.gawk
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-adr-numbering.sh" "$@"
                '';

            # check-engine-capabilities: engine capability single-source
            # gate — docs/engine-capabilities.md is GENERATED from the
            # source census (register.go drivers, graph/v4/removal/undirected
            # method probes, delegation, CGo) and must not drift.
            # --self-test for the fixture mutations, --update to regenerate.
            check-engine-capabilities =
              mkApp "check-engine-capabilities"
                [
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.gnugrep
                  pkgs.findutils
                  pkgs.diffutils
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-engine-capabilities.sh" "$@"
                '';

            # check-generated-artifacts: pre-push freshness sweep over every
            # committed generated artifact (docs-ui.css, error-taxonomy,
            # engine-capabilities, api golden, architecture export) —
            # regenerate + drift-detect in one command. --self-test for the
            # drift/restore plumbing.
            check-generated-artifacts =
              mkApp "check-generated-artifacts"
                [
                  goPkg
                  pkgs.tailwindcss_4
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.gnused
                  pkgs.gnugrep
                  pkgs.diffutils
                  pkgs.findutils
                  pkgs.git
                ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-generated-artifacts.sh" "$@"
                '';

            # erraudit: the all-modules error-policy sweep (the local mirror of
            # the CI error-audit job; CI runs the same script). Runs whatever
            # erraudit is installed on PATH — nothing is vendored. Takes the
            # same arguments as scripts/erraudit-sweep.sh: an optional
            # binary-path override (or ERRAUDIT_BIN), --update-baseline,
            # --self-test.
            erraudit =
              mkApp "erraudit"
                [
                  goPkg
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.findutils
                  pkgs.gawk
                  pkgs.gnugrep
                  pkgs.jq
                ]
                ''
                  # shellcheck disable=SC1091
                  source "$PWD/scripts/go-env.sh"
                  exec ${pkgs.bash}/bin/bash "$PWD/scripts/erraudit-sweep.sh" "$@"
                '';

            check-modules = mkApp "check-modules" [ pkgs.findutils pkgs.gnugrep ] ''
              # Verify every go.mod in the workspace is covered by testModules.
              # Prevents the "CI blind spot" where new modules ship untested.
              expected="${builtins.concatStringsSep " " testModules}"
              failed=false
              while IFS= read -r moddir; do
                # Skip root workspace go.mod
                [ "$moddir" = "." ] && continue
                # Check if this exact path or a parent path is in testModules
                found=false
                for exp in $expected; do
                  if [ "$moddir" = "$exp" ]; then
                    found=true; break
                  fi
                  # Parent coverage: moddir starts with exp/ (e.g. event/v4/eventtest under event/v4)
                  case "$moddir" in
                    "$exp"/*) found=true; break ;;
                  esac
                done
                if [ "$found" = false ]; then
                  echo "WARNING: $moddir has a go.mod but is not in testModules — tests may be missing"
                  failed=true
                fi
              done < <(find . -name go.mod \
                -not -path './vendor/*' \
                -not -path './.git/*' \
                -not -path './example/*' \
                -not -path './scratch/*' \
                -exec dirname {} \; | sed 's|^\./||' | sort)
              if [ "$failed" = true ]; then
                echo "Add missing modules to testModules in flake.nix"
                exit 1
              fi
              echo "All go.mod modules covered by testModules"
            '';

            check-wasm = mkApp "check-wasm" goModules ''
              wasmMods="id/v4 dispatcher/v4 event/v4 command/v4 query/v4 decider/v4"
              failed=0
              for mod in $wasmMods; do
                echo "==> WASM build: $mod"
                (cd "$mod" && GOWORK=off GOOS=js GOARCH=wasm ${goPkg}/bin/go build ./...) || failed=1
              done
              exit "$failed"
            '';

            check-api-stability = mkApp "check-api-stability" goModules ''
              echo "==> API surface check (with -race)"
              (cd cmd/api-stability/v4 && GOWORK=off ${goPkg}/bin/go test -race -count=1 ./...)
            '';

            # check-duplication: CI gate that fails if new code clones are
            # introduced relative to the committed baseline (.art-dupl-baseline.json).
            # art-dupl is nix-provisioned (packages.art-dupl) — a missing
            # binary is a HARD failure, never a silent SKIP.
            # To accept new clones: `art-dupl baseline . --threshold 3 --semantic`
            check-duplication =
              mkApp "check-duplication"
                [
                  pkgs.bash
                  pkgs.git
                  config.packages.art-dupl
                ]
                ''
                  command -v art-dupl >/dev/null 2>&1 || {
                    echo "ERROR: art-dupl not on PATH (nix-provisioned via packages.art-dupl)"
                    exit 1
                  }
                  # Dirty-tree guard: the gate must run against a COMMITTED baseline.
                  # Re-pinning while the baseline is uncommitted validates against
                  # in-flight state and invites pinning foreign half-done code.
                  if ! git diff --quiet -- .art-dupl-baseline.json 2>/dev/null \
                     || ! git diff --cached --quiet -- .art-dupl-baseline.json 2>/dev/null; then
                    echo "ERROR: .art-dupl-baseline.json has uncommitted changes."
                    echo "Commit the baseline first, or restore it: git restore .art-dupl-baseline.json"
                    exit 1
                  fi
                  echo "==> Duplication check (threshold=3, semantic)"
                  art-dupl check . --threshold 3 --semantic
                '';

            # verify-parallel: run module tests in parallel batches (race ON).
            # Cuts ~4min sequential verify to ~1-2min depending on CPU cores.
            verify-parallel = mkApp "verify-parallel" [ goPkg pkgs.bash pkgs.coreutils pkgs.gcc ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/verify-parallel.sh" "$@"
            '';

            # sweep: auto-fix formatting + lint drift. Run after daemon commits
            # or schedule via cron to keep the codebase clean between sessions.
            # Runs nix fmt (gofumpt + goimports + golines) then golangci-lint.
            sweep = mkApp "sweep" [ pkgs.bash pkgs.golangci-lint goPkg ] ''
              echo "==> Formatting (nix fmt)"
              nix fmt
              echo "==> Quick build check"
              ${goPkg}/bin/go build ./... 2>/dev/null || echo "WARN: build has errors (formatting still applied)"
              echo "==> Lint auto-fix (golangci-lint --fix)"
              ${pkgs.golangci-lint}/bin/golangci-lint run --fix --timeout 5m ./... 2>/dev/null || true
              echo "==> Lint sweep (golangci-lint)"
              ${pkgs.golangci-lint}/bin/golangci-lint run --timeout 5m ./... 2>/dev/null || echo "WARN: lint findings remain (review manually)"
              echo "✅ Sweep complete — format + lint applied"
            '';

            check-printf = mkApp "check-printf" [ pkgs.gnugrep pkgs.findutils ] ''
              echo "==> Checking for fmt.Printf in production code"
              if ${pkgs.gnugrep}/bin/grep -R 'fmt\.Printf' --include='*.go' . \
                  | ${pkgs.gnugrep}/bin/grep -v '_test.go' \
                  | ${pkgs.gnugrep}/bin/grep -v '/example/' \
                  | ${pkgs.gnugrep}/bin/grep -v '/testdata/' \
                  | ${pkgs.gnugrep}/bin/grep -v '/cmd/' \
                  | ${pkgs.gnugrep}/bin/grep -v 'doc.go'; then
                echo "ERROR: fmt.Printf found in production code (allowed in tests/examples/cmd/doc comments)"
                exit 1
              fi
              echo "✅ No fmt.Printf in production code"
            '';

            pre-commit = mkApp "pre-commit" [ pkgs.bash pkgs.gnugrep pkgs.findutils ] ''
              ${pkgs.bash}/bin/bash scripts/pre-commit.sh
            '';

            # install-hooks honors (and SETS) core.hooksPath — .githooks is the
            # one canonical hook directory. Writing .git/hooks/pre-commit while
            # hooksPath points elsewhere installs a hook git silently ignores,
            # which is how ALL pre-commit gating died (found 2026-09-15).
            install-hooks = mkApp "install-hooks" [ pkgs.bash pkgs.git ] ''
              git config core.hooksPath .githooks
              mkdir -p .githooks
              cp scripts/pre-commit.sh .githooks/pre-commit
              chmod +x .githooks/pre-commit
              echo "Installed .githooks/pre-commit (core.hooksPath set; BuildFlow chained inside)"
            '';

            ci = mkApp "ci" [ goPkg pkgs.golangci-lint pkgs.bash pkgs.findutils ] ''
              ${pkgs.bash}/bin/bash -c '
                set -e
                echo "=== Build ===" && ${goPkg}/bin/go build ${tagFlags} ${allPaths}
                echo "=== Vet ===" && ${goPkg}/bin/go vet ${tagFlags} ${modulePaths}
                echo "=== Test ===" && ${goPkg}/bin/go test ${tagFlags} ${modulePaths} -count=1
                echo "=== Check Arch ===" && nix run .#check-arch
                echo "=== API Stability ===" && (cd cmd/api-stability/v4 && GOWORK=off ${goPkg}/bin/go run .)
                echo "✅ All CI checks passed"
              '
            '';

            # check-modsums: per-module `go mod tidy -diff` gate — every
            # go.mod/go.sum pair must be exactly what the module graph/v4
            # requires. Kills the missing-go.sum-hash class (builds green
            # under a warm cache, red in cold-cache CI/consumer builds).
            # `-- --fix` is the repair for the workspace-mode go.sum wave:
            # tidy each untidy module in place with this toolchain, commit nothing.
            check-modsums = mkApp "check-modsums" [ goPkg pkgs.bash pkgs.findutils pkgs.coreutils pkgs.gnugrep ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-modsums.sh" "$@"
            '';

            # check-private-deps: no go.mod requires a proxy-invisible
            # (private/unaudited) larsartmann repo — the class that breaks
            # anonymous consumers and credential-less CI module loading.
            check-private-deps = mkApp "check-private-deps" [ pkgs.bash pkgs.findutils pkgs.gnugrep ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/check-private-deps.sh"
            '';

            clean = mkApp "clean" [ goPkg pkgs.trash-cli ] ''
              ${pkgs.trash-cli}/bin/trash-put coverage.out 2>/dev/null || true
              ${goPkg}/bin/go clean -testcache
            '';

            benchstat = mkApp "benchstat" [ benchstat ] ''
              ${benchstat}/bin/benchstat "$@"
            '';

            vulncheck = mkApp "vulncheck" [ goPkg pkgs.govulncheck ] ''
              for mod in ${builtins.concatStringsSep " " testModules}; do
                echo "==> Vulnerability scan: $mod"
                (cd "$mod" && GOWORK=off ${pkgs.govulncheck}/bin/govulncheck ./...)
              done
            '';

            secrets-scan = mkApp "secrets-scan" [ pkgs.gitleaks ] ''
              ${pkgs.gitleaks}/bin/gitleaks detect --source . --no-banner --no-git
              echo "==> Secret scan complete"
            '';

            # Ephemeral service apps — start databases from nixpkgs without
            # Docker or testcontainers. Works on Linux AND macOS with Nix.
            # Usage: nix run .#integration-pg
            #        nix run .#integration-pg -- -run TestPostgresEventStore
            integration-pg =
              mkApp "integration-pg"
                [
                  goPkg
                  pkgs.gcc
                  pkgs.postgresql
                ]
                ''
                  export CGO_ENABLED=1
                  bash "$PWD/scripts/ephemeral-pg.sh" "$@"
                '';

            # Ephemeral Redis Streams broker (nixpkgs, no Docker/VM) for the
            # watermill/v4 adapter tests (TestRedisStreamRoundtrip + broker-edge
            # suite). Mirrors .#integration-pg.
            # Usage: nix run .#integration-redis
            #        nix run .#integration-redis -- go test -C watermill/v4 -run TestRedis ./...
            integration-redis =
              mkApp "integration-redis"
                [
                  goPkg
                  pkgs.redis
                ]
                ''
                  bash "$PWD/scripts/ephemeral-redis.sh" "$@"
                '';

            # Ephemeral NATS JetStream broker (nixpkgs, no Docker/VM) for the
            # watermill/v4 adapter tests (TestNatsJetStreamRoundtrip + the NATS
            # broker-edge suite). Mirrors .#integration-redis.
            # Usage: nix run .#integration-nats
            #        nix run .#integration-nats -- go test -C watermill/v4 -run TestNats ./...
            integration-nats =
              mkApp "integration-nats"
                [
                  goPkg
                  pkgs.nats-server
                ]
                ''
                  export CGO_ENABLED=1
                  bash "$PWD/scripts/ephemeral-nats.sh" "$@"
                '';

            # NixOS VM integration tests — boot a QEMU VM with the database
            # service, forward the port, run Go tests on the host.
            # Hermetic, reproducible, cached by Nix. Requires x86_64-linux + KVM.
            #
            # PostgreSQL also supports ephemeral (no-VM) via .#integration-pg.
            # MySQL/MariaDB requires the VM (init-db broken on NixOS without it).
            #
            # Usage: nix run .#integration-pg-vm
            #        nix run .#integration-mysql-vm
            integration-pg-vm =
              mkApp "integration-pg-vm"
                [
                  goPkg
                  pkgs.gcc
                ]
                ''
                  export CGO_ENABLED=1
                  bash "$PWD/scripts/vm-pg.sh" "$@"
                '';

            integration-mysql-vm =
              mkApp "integration-mysql-vm"
                [
                  goPkg
                  pkgs.gcc
                ]
                ''
                  export CGO_ENABLED=1
                  bash "$PWD/scripts/vm-mysql.sh" "$@"
                '';

            # nspawn variant — ~10x faster than QEMU. Falls back to QEMU if
            # the host lacks uid-range / auto-allocate-uids support.
            # Usage: nix run .#integration-mysql-nspawn
            integration-mysql-nspawn =
              mkApp "integration-mysql-nspawn"
                [
                  goPkg
                  pkgs.gcc
                ]
                ''
                  export CGO_ENABLED=1
                  bash "$PWD/scripts/vm-mysql-nspawn.sh" "$@"
                '';

            # Run all integration tests (ephemeral PG + MySQL sequentially).
            # MySQL uses nspawn (faster) with QEMU fallback.
            integration-all =
              mkApp "integration-all"
                [
                  goPkg
                  pkgs.gcc
                ]
                ''
                  export CGO_ENABLED=1
                  echo "=== Ephemeral PG Integration Tests ==="
                  bash "$PWD/scripts/ephemeral-pg.sh" "$@" || echo "⚠️ PG tests had failures"
                  echo ""
                  echo "=== MySQL Integration Tests (nspawn preferred, QEMU fallback) ==="
                  bash "$PWD/scripts/vm-mysql-nspawn.sh" "$@" || bash "$PWD/scripts/vm-mysql.sh" "$@" || echo "⚠️ MySQL tests had failures"
                '';

            # One-command integration test runner with auto-detection.
            # Detects the best strategy for each database (ephemeral nixpkgs,
            # systemd-nspawn, Docker testcontainers, or QEMU VM) and runs them.
            # Usage: nix run .#test-integration
            #        nix run .#test-integration -- --pg-only --list
            #        nix run .#test-integration -- -- -run TestPostgresEventStore
            test-integration =
              mkApp "test-integration"
                [
                  goPkg
                  pkgs.gcc
                  pkgs.postgresql
                  pkgs.mariadb.client
                ]
                ''
                  export CGO_ENABLED=1
                  bash "$PWD/scripts/test-integration.sh" "$@"
                '';

            # Composite gate: VM checks + ephemeral PG integration tests
            verify-integration =
              mkApp "verify-integration"
                [
                  goPkg
                  pkgs.gcc
                ]
                ''
                  export CGO_ENABLED=1
                  echo "=== Postgres VM Check ==="
                  nix build .#checks.x86_64-linux.postgres-vm -L
                  echo "=== MySQL VM Check ==="
                  nix build .#checks.x86_64-linux.mysql-vm -L
                  echo "=== Ephemeral PG Integration Tests ==="
                  bash "$PWD/scripts/ephemeral-pg.sh" -short
                  echo "✅ All integration checks passed"
                '';

            # Ephemeral Redis for Watermill adapter testing.
            ephemeral-redis = mkApp "ephemeral-redis" [ goPkg pkgs.redis ] ''
              export CGO_ENABLED=1
              bash "$PWD/scripts/ephemeral-redis.sh" "$@"
            '';

            # Ephemeral NATS for Watermill adapter testing.
            ephemeral-nats = mkApp "ephemeral-nats" [ goPkg pkgs.nats-server ] ''
              export CGO_ENABLED=1
              bash "$PWD/scripts/ephemeral-nats.sh" "$@"
            '';

            # Ephemeral Dgraph for dgraphengine integration testing.
            # Usage: nix run .#ephemeral-dgraph                # start Dgraph only
            #        nix run .#ephemeral-dgraph -- go test ./... # arbitrary command
            ephemeral-dgraph = mkApp "ephemeral-dgraph" [ goPkg pkgs.dgraph ] ''
              export CGO_ENABLED=1
              bash "$PWD/scripts/ephemeral-dgraph.sh" "$@"
            '';

            # Dgraph integration/v4 tests — starts ephemeral Dgraph, runs tests, tears down.
            # Usage: nix run .#integration-dgraph
            #        nix run .#integration-dgraph -- -run TestDgraph_ScanBackend
            integration-dgraph = mkApp "integration-dgraph" [ goPkg pkgs.dgraph ] ''
              export CGO_ENABLED=1
              bash "$PWD/scripts/ephemeral-dgraph.sh" "$@"
            '';

            # Cross-backend test suite: SQLite, Pebble, bbolt, DuckDB, PG, MySQL.
            test-all-backends =
              mkApp "test-all-backends" [ goPkg pkgs.gcc pkgs.postgresql pkgs.redis pkgs.nats-server pkgs.dgraph ]
                ''
                  export CGO_ENABLED=1
                  bash "$PWD/scripts/test-all-backends.sh" "$@"
                '';

            verify =
              mkApp "verify"
                [
                  goPkg
                  pkgs.golangci-lint
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.findutils
                  pkgs.gawk
                  pkgs.gnugrep
                  pkgs.gcc
                  pkgs.util-linux
                ]
                ''
                  # In-verify load threshold (M05): refuse the launch under
                  # load instead of burning the attempt 30+ min deep. Retry
                  # recipe and VERIFY_FORCE=1 escape hatch printed on refusal.
                  ${pkgs.bash}/bin/bash "$PWD/scripts/verify-load-guard.sh" || exit $?
                  # Loud toolchain gate (W3 Q4 ruling): go.work contract vs
                  # the selected toolchain; fails loud on the GOTOOLCHAIN trap.
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-go-version.sh" || exit 1
                  # Placeholder-hash tripwire (2026-10-23): a fake hash in
                  # flake.nix evaluates fine and only fails minutes into a
                  # realisation, so catch it in the first second.
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-nix-hashes.sh" || exit 1
                  # Cheap structural ratchets, deliberately BEFORE the 20-minute
                  # build: file-size (previously app-only, so AGENTS.md's "fails
                  # CI" was false), package surface, production import cycles.
                  ${pkgs.bash}/bin/bash scripts/check-file-size.sh || exit 1
                  ${pkgs.bash}/bin/bash scripts/check-package-surface.sh || exit 1
                  ${pkgs.bash}/bin/bash scripts/check-cycles.sh || exit 1
                  # Advisory verify-window lock (W3 Q5): fail loud on
                  # contention instead of interleaving with another session.
                  # shellcheck disable=SC1091  # sourced lib lives beside the script
                  source "$PWD/scripts/lib/verify-lock.sh"
                  verify_lock_acquire || exit 1
                  export CGO_ENABLED=1
                  # The bbolt AutoCRUD soak measures 8-20m under load
                  # (509-1145s observed 2026-08-16), above the 8m per-package
                  # timeout below; skip it here and cover it via dedicated soak
                  # runs (#test, #test-all-backends, manual).
                  export SOAK_SKIP_BOLT=1
                  ${pkgs.bash}/bin/bash scripts/verify-docs.sh && \
                  echo "=== Module Coverage ===" && nix run .#check-modules && \
                  # docserver-css hoisted to the FRONT (2026-11-22): it needs
                  # only tailwind, so a stale artifact fails in seconds here
                  # instead of ~40 min in, after test+race+lint (the 14-53
                  # §f.29 lesson). The flake-check's generated-artifacts leg
                  # re-covers it for that job.
                  echo "=== Check Docserver CSS ===" && nix run .#check-docserver-css && \
                  echo "=== Build ===" && ${goPkg}/bin/go build ${tagFlags} ${allPaths} && \
                  echo "=== Vet ===" && ${goPkg}/bin/go vet ${tagFlags} ${modulePaths} && \
                  # Test 10m / Race 12m per package (was 8m both): the quic
                  # convergence suite and duckdb AutoCRUD pushed packages near
                  # the old bound under load + race (15s poll near-miss
                  # observed 2026-08-16); headroom is cheap, flakes are not.
                  # -p caps parallel package builds (default 4): the composed
                  # storm on the shared 24-28-user host starved even modest
                  # packages at full parallelism under load 30+ (2026-09-19/20,
                  # three burned verify attempts). Override upward in a quiet
                  # window: VERIFY_TEST_P=$(nproc) nix run .#verify
                  # Coverage REUSE (2026-10-27): the Test step emits the merged
                  # coverprofile, so check-coverage consumes it instead of
                  # re-running the whole suite (that duplicate pass cost 8-12
                  # min per verify). Same run, same measurement — only once.
                  # Escape hatch: delete build/coverage/merged.out and the
                  # gate re-measures on its own.
                  mkdir -p build/coverage && \
                  echo "=== Test (coverage-producing) ===" && ${goPkg}/bin/go test ${tagFlags} ${modulePaths} -count=1 -timeout=10m -p "''${VERIFY_TEST_P:-4}" -covermode=atomic -coverprofile=build/coverage/merged.out && \
                  echo "=== Race ===" && ${goPkg}/bin/go test ${tagFlags} ${modulePaths} -race -count=1 -timeout=12m -p "''${VERIFY_TEST_P:-4}" && \
                  echo "=== Lint ===" && nix run .#lint && \
                  echo "=== Check Arch ===" && nix run .#check-arch && \
                  echo "=== Check Modsums ===" && nix run .#check-modsums && \
                  # check-lint-config is the superset of check-depguard: config
                  # verify + depguard allow-list + formatters.enable pin.
                  echo "=== Check Lint Config ===" && nix run .#check-lint-config && \
                  echo "=== Check Duplication ===" && nix run .#check-duplication && \
                  echo "=== Check Architecture Reference ===" && nix run .#check-architecture-reference && \
                  echo "=== Check Turso Version Citations ===" && nix run .#check-turso-version && \
                  echo "=== Check Templ ===" && nix run .#check-templ && \
                  echo "=== Check CUE Config ===" && nix run .#check-cue-config && \
                  echo "=== Check Bench Gate ===" && nix run .#check-bench-gate && \
                  echo "=== Check Coverage ===" && if [ -s build/coverage/merged.out ]; then nix run .#check-coverage -- --profile build/coverage/merged.out; else echo "::warning::no coverprofile from the Test step — re-measuring" >&2; nix run .#check-coverage; fi && \
                  echo "=== API Stability ===" && nix run .#check-api-stability && \
                  echo "=== Untested Exports ===" && nix run .#check-untested-exports && \
                  echo "=== Test Sleeps ===" && nix run .#check-test-sleeps && \
                  echo "=== Test Skips ===" && nix run .#check-test-skips && \
                  echo "=== Test Matrix ===" && nix run .#check-test-matrix && \
                  echo "=== Systemscenario Adoption ===" && nix run .#check-systemscenario-adoption && \
                  echo "=== Check Error Taxonomy ===" && nix run .#check-error-taxonomy && \
                  echo "=== Error Taxonomy Tests ===" && nix run .#check-error-taxonomy-tests && \
                  echo "=== Check Schema Compat ===" && nix run .#check-schema-compat -- --self-test && \
                  echo "=== Check md-go ===" && nix run .#check-md-go && \
                  echo "=== Doc Check ===" && (cd cmd/doc-check/v4 && GOWORK=off ${goPkg}/bin/go run . ../../../SKILL.md ../../../.agents/skills/go-cqrs-lite/references/*.md ../../../AGENTS.md ../../../README.md ../../../*/README.md ../../../*/*/README.md ../../../*/*/*/README.md ../../../TODO_LIST.md ../../../ROADMAP.md ../../../FEATURES.md ../../../CONTRIBUTING.md ../../../docs/DOMAIN_LANGUAGE.md ../../../docs/METAENGINE_DOMAIN_LANGUAGE.md) && \
                  echo "✅ All verification checks passed"
                '';

            # check-flake-lock-coherence (F250b leg 1): refuse the
            # incoherent-commit shape — a hash-pinned lock input's rev
            # bumped while zero sha256 lines moved in tracked .nix files
            # (the 2026-10-23 late-breakage class). Default compares HEAD
            # vs worktree; --baseline <rev> for range audits.
            check-flake-lock-coherence =
              mkApp "check-flake-lock-coherence" [ pkgs.bash pkgs.git pkgs.jq pkgs.gnugrep pkgs.gawk ]
                ''
                  ${pkgs.bash}/bin/bash "$PWD/scripts/check-flake-lock-coherence.sh" "$@"
                '';

            # verify-serial: the loud-box fallback tier (:1343) — same gate
            # list as #verify (runs it via VERIFY_FORCE), package
            # parallelism 1, no aggregate load precondition, outer wall
            # clock. See scripts/verify-serial.sh for the timeout honesty
            # note. --self-test checks the plumbing only.
            verify-serial = mkApp "verify-serial" [ goPkg pkgs.bash pkgs.coreutils ] ''
              ${pkgs.bash}/bin/bash "$PWD/scripts/verify-serial.sh" "$@"
            '';

            # doc-check: scoped standalone doc-reference gate (the same
            # corpus #verify checks inline). Zero-warning policy: exits
            # non-zero on ANY broken reference, parse warning, or alias
            # ambiguity.
            doc-check = mkApp "doc-check" [ goPkg pkgs.bash ] ''
              cd cmd/doc-check/v4
              GOWORK=off ${goPkg}/bin/go run . \
                ../../../SKILL.md \
                ../../../.agents/skills/go-cqrs-lite/references/*.md \
                ../../../AGENTS.md \
                ../../../README.md \
                ../../../*/README.md \
                ../../../*/*/README.md \
                ../../../*/*/*/README.md \
                ../../../TODO_LIST.md \
                ../../../ROADMAP.md \
                ../../../FEATURES.md \
                ../../../CONTRIBUTING.md \
                ../../../docs/DOMAIN_LANGUAGE.md \
                ../../../docs/METAENGINE_DOMAIN_LANGUAGE.md
            '';

            # verify-fast: same as verify but passes -short to skip soak tests
            # (benchkit 35s soak suite). Use for rapid iteration during development.
            verify-fast =
              mkApp "verify-fast"
                [
                  goPkg
                  pkgs.golangci-lint
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.findutils
                  pkgs.gawk
                  pkgs.gnugrep
                  pkgs.gcc
                ]
                ''
                  export CGO_ENABLED=1
                  ${pkgs.bash}/bin/bash scripts/check-nix-hashes.sh && \
                  ${pkgs.bash}/bin/bash scripts/check-file-size.sh && \
                  ${pkgs.bash}/bin/bash scripts/check-package-surface.sh && \
                  ${pkgs.bash}/bin/bash scripts/check-cycles.sh && \
                  ${pkgs.bash}/bin/bash scripts/verify-docs.sh && \
                  # docserver-css runs early (needs only tailwind): a stale
                  # artifact fails in seconds, not after the test legs.
                  echo "=== Check Docserver CSS ===" && nix run .#check-docserver-css && \
                  echo "=== Build ===" && ${goPkg}/bin/go build ${tagFlags} ${allPaths} && \
                  echo "=== Vet ===" && ${goPkg}/bin/go vet ${tagFlags} ${modulePaths} && \
                  # Same package-parallelism cap as #verify: uncapped, the
                  # heaviest packages starve the rest of the suite and produce
                  # false timeouts (see the GT_P note in go-test-shuffled.sh).
                  echo "=== Test (short) ===" && ${goPkg}/bin/go test ${tagFlags} ${modulePaths} -short -count=1 -timeout=5m -p "''${VERIFY_TEST_P:-4}" && \
                  echo "=== Race (short) ===" && ${goPkg}/bin/go test ${tagFlags} ${modulePaths} -short -race -count=1 -timeout=10m -p "''${VERIFY_TEST_P:-4}" && \
                  echo "=== Lint ===" && nix run .#lint && \
                  echo "=== Check Arch ===" && nix run .#check-arch && \
                  # check-lint-config is the superset of check-depguard: config
                  # verify + depguard allow-list + formatters.enable pin.
                  echo "=== Check Lint Config ===" && nix run .#check-lint-config && \
                  echo "=== Check Duplication ===" && nix run .#check-duplication && \
                  echo "=== Check Architecture Reference ===" && nix run .#check-architecture-reference && \
                  echo "=== Check Turso Version Citations ===" && nix run .#check-turso-version && \
                  echo "=== Check Templ ===" && nix run .#check-templ && \
                  echo "=== Check CUE Config ===" && nix run .#check-cue-config && \
                  echo "=== Check Bench Gate ===" && nix run .#check-bench-gate && \
                  # NOT reused like #verify does: this app's test steps are
                  # -short, and short-mode coverage is a DIFFERENT (lower)
                  # number than the full-run baseline the floor file records.
                  # Feeding it in would fail every floor for the wrong reason.
                  echo "=== Check Coverage ===" && nix run .#check-coverage && \
                  echo "=== Untested Exports ===" && nix run .#check-untested-exports && \
                  echo "=== Test Sleeps ===" && nix run .#check-test-sleeps && \
                  echo "=== Test Skips ===" && nix run .#check-test-skips && \
                  echo "=== Test Matrix ===" && nix run .#check-test-matrix && \
                  echo "=== Systemscenario Adoption ===" && nix run .#check-systemscenario-adoption && \
                  echo "=== Check Schema Compat ===" && nix run .#check-schema-compat -- --self-test && \
                  echo "=== Check md-go ===" && nix run .#check-md-go && \
                  echo "=== API Stability ===" && nix run .#check-api-stability && \
                  echo "✅ All fast verification checks passed (soak tests skipped)"
                '';
          };
        };

      flake = {
        overlays.cqrs-lint = final: _prev: {
          cqrs-lint = self.packages.${final.stdenv.system}.cqrs-lint;
        };
        # All four CLIs under cmd/<name>/v4 as one overlay.
        overlays.cli =
          final: _prev:
          builtins.listToAttrs (
            map
              (name: {
                inherit name;
                value = self.packages.${final.stdenv.system}.${name};
              })
              [
                "cqrs-lint"
                "cqrs-gen"
                "cqrs-upgrade"
                "cqrs-bench"
              ]
          );
      };
    };
}

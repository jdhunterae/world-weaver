# World Weaver — World Generation and Simulation Architecture

**Status:** Accepted design direction; implementation details remain provisional  
**Milestone:** M2 — Seeded Procedural Geography  
**Date:** 2026-11-30

## 1. Purpose

World Weaver generates an initial environment and its inhabitants, then observes the history that emerges from their interactions. Geography, ecology, and civilization should arise from conditions and rules rather than scripted outcomes. Settlement is a possible consequence of successful resource logistics, not an imposed objective.

## 2. Reproducibility contract

A master world generation seed governs the entire initial world state, including geography, hydrology, environmental conditions, vegetation, resources, animal populations, tribes, population densities, starting locations, and initial leadership characteristics as those systems become available.

The same master seed, resolved generation configuration, algorithm versions, and generation parameter-change sequence must reproduce the same initial state within the supported deterministic execution environment. A seed alone is sufficient only when all other inputs are identical. Generation must not depend on wall-clock time, unordered iteration, or presentation behavior.

Independent generation subsystems may derive deterministic random streams from the master seed. Stable named streams are a proposed implementation technique, not a finalized algorithm. The purpose is to avoid accidental coupling between unrelated generation stages while retaining a single shareable world identity.

The ongoing simulation uses a separate random seed/state. Identical initial worlds may therefore develop different histories. Reproducing a complete history additionally requires identical simulation rules, configuration, randomness, and external inputs. Different simulation seeds permit, but do not guarantee, different outcomes.

## 3. Creation and persistence modes

| Mode | Behavior |
|---|---|
| Random World | Select a seed and valid generation parameters automatically; the user discovers the result without needing to configure it. |
| Custom World | Accept high-level preferences such as geographic size, ruggedness, water coverage tendency, precipitation, and temperature. Resolve them into technical generation parameters. |
| Recreate World | Use a supplied seed with matching defaults, or import a complete world recipe to reproduce an initial state. |
| Continue Simulation | Resume an existing simulation from a saved state rather than regenerating its initial conditions. |

All creation modes converge on the same validated configuration and generation engine. Preferences influence outcomes rather than guaranteeing particular features. The engine does not need to know which creation mode supplied its configuration.

Three distinct persistence artifacts are planned:

- **World recipe:** master seed, resolved parameters, relevant algorithm versions, and any generation adjustments needed to reproduce the initial state.
- **World snapshot:** actual initial geographic and ecological state, including inhabitants, preserving the generated result independently of later generator changes (subject to format compatibility).
- **Simulation save:** current world state, inhabitants, resources, knowledge, evidence, leadership, calendar, and random state needed to resume history.

Serialization formats and compatibility policies are deferred.

## 4. Geographic development

Generate underlying geographic conditions rather than placing terrain categories independently. Terrain classifications describe the resulting conditions. A mountain may also be forested; elevation, water, moisture, and vegetation are distinct properties.

The accepted direction is seeded elevation initialization followed by deterministic geographic maturation. Coherent noise is the preferred starting candidate; independent noise remains useful for experimentation. Neighborhood smoothing reduces local irregularities, while simplified thermal erosion transfers material downhill when slopes exceed a stability threshold. These are distinct operations. Excessive smoothing can erase desirable geographic variation.

Full tectonic simulation is a desirable future extension, not an M2 requirement. The initial elevation source should be replaceable without rewriting downstream hydrology or ecology.

Proposed generation sequence:

1. Validate configuration and establish the spatial domain.
2. Initialize a seeded elevation field.
3. Apply neighborhood smoothing passes.
4. Apply simplified thermal erosion passes.
5. Establish sea level, drainage, water accumulation, rivers, and lakes.
6. Derive environmental suitability and initial vegetation/resource conditions.
7. Derive terrain classifications.
8. Initialize ecosystem and inhabitants as their systems become available.
9. Validate and finalize the initial world state.

Hydraulic erosion is deferred until drainage is working; future implementations may alternate drainage calculations and erosion passes. Climate/hydrology feedback, tectonics, and geological change during inhabited time are also deferred.

## 5. Stepwise generation and observability

Generation is an observable, stepwise process rather than an opaque operation. A generation session maintains its current stage, iteration, geographic state, and active parameters. It can advance one pass at a time or run automatically to completion. Generation iterations are abstract transformation steps, not days or calibrated geological durations.

For neighborhood transformations, calculate changes from the previous state and commit them together. Double buffering or accumulated deltas are preferred to in-place updates that introduce traversal-direction bias. Material transfer rules must account for aggregate outgoing transfers and boundary conditions.

Development controls should support inspection, stepping, pausing, resetting, and adjustment of subsequent passes. The controller handles timing and input; the generator handles transformations. Standard users receive high-level creation preferences rather than low-level erosion or smoothing controls. Watching generation may be offered without exposing its technical controls.

Changing parameters during a session changes the generation inputs. Reproduction requires recording those changes or restarting with a complete fixed recipe. Spatial dimensions and physical resolution remain fixed during a session; initialization changes require reinitialization. Exact interactive editing and replay mechanisms are deferred.

Diagnostics should precede complex transformations: elevation minimum, maximum, mean, variance, neighboring slopes, changed tile count, material conservation where applicable, and execution duration. Timing is diagnostic, not a generation input. Rendering and inspection must not change generated state or consume its randomness.

## 6. Model, controller, and presentation

Preserve the existing MVC-inspired separation:

| Component | Responsibility |
|---|---|
| Position | Canonical spatial reference and coordinate operations. |
| Tile | Local geographic model state, independent of rendering. |
| World | Spatial organization, geographic access, and authoritative environmental state through appropriate subsystems. |
| Generator | Construct and transform initial world state. |
| Simulation | Advance time, resolve actions, coordinate consequences across systems. |
| Controller | Application lifecycle, commands, scheduling, and generation controls. |
| Renderer | Read-only presentation and diagnostics. |

Position associates information without owning it. Each subsystem owns authoritative information for its domain. Tile should not become a container for every historical, ecological, or social property. Dense geographic arrays, sparse occupancy/evidence indexes, and chronological event logs may use different storage strategies while sharing Position.

The world can exist without an active simulation. Generation and simulation can both operate headlessly. Exact package boundaries, read-only interfaces, and observation-service placement will be determined when concrete implementations justify them.

## 7. Inhabitants and environmental interaction

Inhabitants observe opportunities, evaluate them according to needs and capabilities, and request actions. The simulation resolves actions and their consequences; inhabitants do not directly modify authoritative environmental state. Multiple actors may compete for the same resources, and an observed opportunity does not guarantee successful execution.

World queries provide candidate locations and relevant metadata rather than choosing an inhabitant's preferred destination. Decisions remain with the collective or expedition. Distance, travel cost, resource availability, danger, and relationships may influence evaluation. Observations must be limited by perception and acquired knowledge, not unrestricted access to authoritative state.

Range of influence represents practical reach, not ownership. Overlapping ranges do not automatically imply hostility. Camps are movable logistical centers. Nomadic hunter-gatherers are the initial human societal model; settlement may emerge when staying becomes more advantageous than relocating.

Expeditions may span multiple ticks and retain their last known rendezvous rather than automatically learning that their tribe has moved. They can reassess objectives, search, wait, survive independently, or eventually develop separate leadership and allegiance. Exact behavioral rules are deferred.

## 8. Evidence, memory, and history

Activity may leave physical evidence: tracks, scent, stumps, carcasses, disturbed vegetation, and abandoned camps. Evidence is associated with a position, persists independently of its producer, and may decay or become undetectable. It is incomplete and does not necessarily reveal identity, exact events, or causality.

Distinguish three ways the past influences the present:

- Environmental evidence and persistent physical consequences.
- Collective knowledge and memory acquired through observation or communication.
- Authoritative historical records for observers and analysis.

Current occupancy is separate from evidence. Inhabitants may follow traces of prey or other collectives without knowing their current locations. The absence of evidence is not proof of absence. Different inhabitants may detect or interpret different traces.

Sparse position-indexed evidence storage is a candidate design, not a committed representation. Decay, detection, aggregation, and communication rules remain deferred.

## 9. M2 implementation roadmap

| Exercise | Objective |
|---|---|
| M2.1 | Generation configuration, master seed handling, lifecycle, and spatial scale. |
| M2.2 | Elevation representation, neighborhood access, and physical distance. |
| M2.3 | Seeded primitive landscape and coherent elevation generation. |
| M2.4 | Elevation rendering, statistics, and manual generation stepping. |
| M2.5 | Neighborhood smoothing and simultaneous updates. |
| M2.6 | Simplified thermal erosion. |
| M2.7 | Sea level, drainage, water accumulation, rivers, and lakes. |
| M2.8 | Environmental suitability and initial terrain classification. |
| M2.9 | Integration, reproducibility tests, and validation. |

M2 establishes geography, not the full living ecosystem. Later population initialization must participate in the same master-seed contract as those systems are implemented. Hydrology may warrant a separate milestone if complexity grows.

## 10. Open implementation decisions

The following are not yet finalized: physical tile size and its representation in World; map dimensions; regional versus self-contained boundary behavior; noise algorithm and numeric representation; neighborhood topology; erosion thresholds and rates; hydrology and climate algorithms; random stream derivation; configuration schema and version compatibility; observation interfaces; and save formats.

A 200 × 200 grid with 500-meter square tiles (100 × 100 km) is a proposed development baseline, not an accepted or calibrated default. A finite regional map is the preferred candidate, with broader geographic context as a future extension; boundary rules require explicit design.

## 11. Acceptance principles

Randomness establishes circumstances; rules determine consequences. Generation is reproducible and inspectable. Geography is not a scripted cultural outcome. Position is a shared spatial reference, not a universal state container. Inhabitants possess imperfect knowledge. Intentions are not guaranteed outcomes. History emerges from simulation rather than being prescribed.

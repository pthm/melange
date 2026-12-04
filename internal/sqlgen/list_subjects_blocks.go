package sqlgen

import "fmt"

// applyWildcardExclusion adds a wildcard exclusion predicate if plan excludes wildcards.
func applyWildcardExclusion(q *TupleQuery, plan ListPlan, tableAlias string) {
	if plan.ExcludeWildcard() {
		q.Where(Ne{Left: Col{Table: tableAlias, Column: "subject_id"}, Right: Lit("*")})
	}
}

// applyExclusionPredicates adds exclusion predicates to the query.
// When useCTE is true, skips predicates (applied via CTE anti-join instead).
func applyExclusionPredicates(q *TupleQuery, config ExclusionConfig, useCTE bool) {
	if useCTE {
		return
	}
	for _, pred := range config.BuildPredicates() {
		q.Where(pred)
	}
}

// memberExclusionPredicates builds exclusion predicates for the subject a
// userset block returns (memberID), not the userset tuple that produced it.
// Returns nil when the CTE path applies exclusions instead.
func memberExclusionPredicates(plan ListPlan, memberID Expr) []Expr {
	if plan.UseCTEExclusion || !plan.HasExclusion {
		return nil
	}
	return buildExclusionInput(plan.Analysis, plan.graph(), plan.DatabaseSchema, ObjectID,
		Param("p_subject_type"), memberID).BuildPredicates()
}

// BuildListSubjectsBlocks builds all query blocks for a list_subjects function.
// Returns a BlockSet with Primary and optionally Secondary blocks.
func BuildListSubjectsBlocks(plan ListPlan) (BlockSet, error) {
	usersetFilterBlocks, usersetFilterSelf, err := buildListSubjectsUsersetFilterBlocks(plan)
	if err != nil {
		return BlockSet{}, err
	}

	regularBlocks, err := buildListSubjectsRegularBlocks(plan)
	if err != nil {
		return BlockSet{}, err
	}

	return BlockSet{
		Primary:       regularBlocks,
		Secondary:     usersetFilterBlocks,
		SecondarySelf: usersetFilterSelf,
	}, nil
}

// buildListSubjectsUsersetFilterBlocks builds the userset filter path blocks.
// The userset filter path is ALWAYS built because any subject can be a userset
// reference (e.g., document:1#writer), even when there are no [group#member]
// patterns in the model.
func buildListSubjectsUsersetFilterBlocks(plan ListPlan) (blocks []TypedQueryBlock, selfBlock *TypedQueryBlock, err error) {
	directBlock := buildListSubjectsUsersetFilterDirectBlock(plan)

	var composedBlocks []TypedQueryBlock
	composedBlocks, err = buildListSubjectsComposedClosureBlocks(
		plan,
		"v_filter_type || '#' || v_filter_relation",
		"v_filter_type",
		plan.HasExclusion,
	)
	if err != nil {
		return nil, nil, err
	}

	selfBlock = buildListSubjectsUsersetFilterSelfBlock(plan)

	blocks = make([]TypedQueryBlock, 0, 1+len(composedBlocks))
	blocks = append(blocks, directBlock)
	blocks = append(blocks, composedBlocks...)

	return blocks, selfBlock, nil
}

// buildListSubjectsUsersetFilterDirectBlock builds the userset filter block for list_subjects.
// Handles queries like "list_subjects for folder:1.viewer with filter group#member".
// Finds tuples where the subject is a userset (e.g., group:fga#member_c4) and checks
// if the userset relation satisfies the filter relation via closure.
func buildListSubjectsUsersetFilterDirectBlock(plan ListPlan) TypedQueryBlock {
	closureExistsStmt := SelectStmt{
		ColumnExprs: []Expr{Int(1)},
		FromExpr:    ClosureTable(plan.Inline.ClosureRows, "subj_c"),
		Where: And(
			Eq{Left: Col{Table: "subj_c", Column: "object_type"}, Right: Param("v_filter_type")},
			Eq{Left: Col{Table: "subj_c", Column: "relation"}, Right: UsersetRelation{Source: Col{Table: "t", Column: "subject_id"}}},
			Eq{Left: Col{Table: "subj_c", Column: "satisfying_relation"}, Right: Param("v_filter_relation")},
		),
	}

	subjectExpr := Alias{
		Expr: NormalizedUsersetSubject(Col{Table: "t", Column: "subject_id"}, Param("v_filter_relation")),
		Name: "subject_id",
	}

	stmt := SelectStmt{
		Distinct:    true,
		ColumnExprs: []Expr{subjectExpr},
		FromExpr:    TableAs("", "melange_tuples", "t"),
		Where: And(
			Eq{Left: Col{Table: "t", Column: "object_type"}, Right: Lit(plan.ObjectType)},
			In{Expr: Col{Table: "t", Column: "relation"}, Values: plan.AllSatisfyingRelations},
			Eq{Left: Col{Table: "t", Column: "object_id"}, Right: ObjectID},
			Eq{Left: Col{Table: "t", Column: "subject_type"}, Right: Param("v_filter_type")},
			HasUserset{Source: Col{Table: "t", Column: "subject_id"}},
			Or(
				Eq{Left: UsersetRelation{Source: Col{Table: "t", Column: "subject_id"}}, Right: Param("v_filter_relation")},
				ExistsExpr(closureExistsStmt),
			),
			CheckPermission{
				Schema:      plan.DatabaseSchema,
				Subject:     SubjectRef{Type: Param("v_filter_type"), ID: Col{Table: "t", Column: "subject_id"}},
				Relation:    plan.Relation,
				Object:      LiteralObject(plan.ObjectType, ObjectID),
				ExpectAllow: true,
				Graph:       plan.graph(),
			},
		),
	}

	return TypedQueryBlock{
		Comments: []string{
			"-- Userset filter: find userset tuples that match and return normalized references",
		},
		Query: stmt,
	}
}

// buildListSubjectsUsersetFilterSelfBlock builds the self-referential userset filter block.
// Returns the object itself as a userset reference when filter type matches object type.
func buildListSubjectsUsersetFilterSelfBlock(plan ListPlan) *TypedQueryBlock {
	// The self-candidate arm is valid when v_filter_relation satisfies plan.Relation
	// on plan.ObjectType. That set is exactly plan.Analysis.SatisfyingRelations, so
	// test it with a static IN-list instead of an EXISTS over the full inlined
	// closure VALUES (same fold usersetSelfSatisfyingExpr applies check-side).
	subjectExpr := Alias{
		Expr: Concat{Parts: []Expr{ObjectID, Lit("#"), Param("v_filter_relation")}},
		Name: "subject_id",
	}

	stmt := SelectStmt{
		ColumnExprs: []Expr{subjectExpr},
		Where: And(
			Eq{Left: Param("v_filter_type"), Right: Lit(plan.ObjectType)},
			In{Expr: Param("v_filter_relation"), Values: plan.Analysis.SatisfyingRelations},
		),
	}

	return &TypedQueryBlock{
		Comments: []string{
			"-- Self-candidate: when filter type matches object type",
			"-- e.g., querying document:1.viewer with filter document#writer",
			"-- should return document:1#writer if writer satisfies the relation",
		},
		Query: stmt,
	}
}

// buildListSubjectsRegularBlocks builds the regular (non-userset-filter) path blocks.
func buildListSubjectsRegularBlocks(plan ListPlan) ([]TypedQueryBlock, error) {
	blocks := []TypedQueryBlock{buildListSubjectsDirectBlock(plan)}

	blocks = append(blocks, buildTypedListSubjectsComplexClosureBlocks(plan)...)

	composedBlocks, err := buildListSubjectsComposedClosureBlocks(
		plan, "p_subject_type", "p_subject_type", plan.HasExclusion,
	)
	if err != nil {
		return nil, err
	}
	blocks = append(blocks, composedBlocks...)

	if plan.HasUsersetPatterns {
		usersetBlocks, err := buildListSubjectsUsersetPatternBlocks(plan)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, usersetBlocks...)
	}

	if plan.AllowWildcard && plan.HasExclusion {
		blocks = append(blocks, buildListSubjectsNarrowedWildcardBlock(plan))
	}
	blocks = append(blocks, buildListSubjectsReincludedBlocks(plan)...)

	return blocks, nil
}

// buildListSubjectsReincludedBlocks lists the users that a nested exclusion in
// the subtract takes back out of it: with `everyone but not (member but not
// banned)`, a banned member is not subtracted and keeps the wildcard grant.
// OpenFGA lists such a user beside '*', which tells them apart from the
// members the subtract removes. The other blocks only name subjects with their
// own grant tuples, so offer the subjects the subtract's base names, kept by
// the full check. A relation that cannot surface '*' needs no such block: a
// subject the check keeps there has a grant of its own, which the other
// blocks list.
func buildListSubjectsReincludedBlocks(plan ListPlan) []TypedQueryBlock {
	relations := reincludedSubjectRelations(plan)
	if !plan.AllowWildcard || len(relations) == 0 {
		return nil
	}
	subject := Col{Table: "t", Column: "subject_id"}
	q := Tuples(plan.DatabaseSchema, "t").
		ObjectType(plan.ObjectType).
		Relations(relations...).
		Where(
			Eq{Left: Col{Table: "t", Column: "object_id"}, Right: ObjectID},
			Eq{Left: Col{Table: "t", Column: "subject_type"}, Right: Param("p_subject_type")},
			NoUserset{Source: subject},
			Ne{Left: subject, Right: Lit("*")},
			subjectCheck(plan.DatabaseSchema, plan.graph(), plan.Relation, plan.ObjectType, subject),
		).
		SelectCol("subject_id").
		Distinct()
	return []TypedQueryBlock{{
		Comments: []string{"-- Users a nested exclusion in the subtract re-includes"},
		Query:    q.Build(),
	}}
}

// withReincludedSubjects adds the plan's re-included subjects to tail, a
// wildcard tail query, which lists '*' without them (see
// wildcardSubjectsTailWhere).
func withReincludedSubjects(plan ListPlan, tail SQLer) SQLer {
	blocks := buildListSubjectsReincludedBlocks(plan)
	if len(blocks) == 0 {
		return tail
	}
	return Raw(RenderUnionBlocks(append([]QueryBlock{{Query: tail}}, renderTypedQueryBlocks(blocks)...)))
}

// reincludedSubjectRelations returns the relations whose tuples name the
// subjects that an exclusion nested in the plan's subtract can re-include:
// the same-object grants of the subtracted relation when it has an exclusion
// of its own (`but not blocked`, blocked: member but not banned), or of the
// base of an inline one (`but not (member but not banned)`).
//
// OpenFGA re-includes a user only when the nested exclusion is the whole
// subtract and reports the user itself. A union drops the users its operands
// report as removed, and an intersection only names the users every operand
// has, so a relation with several subtracted terms, or one whose nested base
// intersects, returns nil and lists '*' alone.
func reincludedSubjectRelations(plan ListPlan) []string {
	a, g := plan.Analysis, plan.graph()
	var base string
	switch {
	case len(a.ExcludedRelations) == 1 && len(a.ExcludedIntersectionGroups) == 0 && len(a.ExcludedParentRelations) == 0:
		if excluded := g.lookup[a.ObjectType+"."+a.ExcludedRelations[0]]; excluded != nil && excluded.Features.HasExclusion {
			base = excluded.Relation
		}
	case len(a.ExcludedRelations) == 0 && len(a.ExcludedIntersectionGroups) == 1 && len(a.ExcludedParentRelations) == 0:
		if parts := a.ExcludedIntersectionGroups[0].Parts; len(parts) == 1 && parts[0].ExcludedRelation != "" && !parts[0].IsThis && parts[0].ParentRelation == nil {
			base = parts[0].Relation
		}
	}
	if base == "" {
		return nil
	}
	grants := g.sameObjectGrants(a.ObjectType, base)
	for _, rel := range grants {
		if ra := g.lookup[a.ObjectType+"."+rel]; ra != nil && ra.Features.HasIntersection {
			return nil
		}
	}
	return grants
}

// buildListSubjectsNarrowedWildcardBlock lists the users a wildcard grant
// still covers once an exclusion narrows it (`b but not r1` with `b:
// [user:*]`). The '*' row is excluded, so it cannot stand for them, and the
// other blocks only name subjects with their own grant tuples. Offer every
// concrete subject named on the object, kept by the full check, but only
// when '*' itself is denied: otherwise '*' already represents them.
func buildListSubjectsNarrowedWildcardBlock(plan ListPlan) TypedQueryBlock {
	subject := Col{Table: "t", Column: "subject_id"}
	q := Tuples(plan.DatabaseSchema, "t").
		ObjectType(plan.ObjectType).
		Where(
			Eq{Left: Col{Table: "t", Column: "object_id"}, Right: ObjectID},
			Eq{Left: Col{Table: "t", Column: "subject_type"}, Right: Param("p_subject_type")},
			NoUserset{Source: subject},
			Ne{Left: subject, Right: Lit("*")},
			wildcardDenied(plan.DatabaseSchema, plan.graph(), plan.Relation, plan.ObjectType),
			subjectCheck(plan.DatabaseSchema, plan.graph(), plan.Relation, plan.ObjectType, subject),
		).
		SelectCol("subject_id").
		Distinct()
	return TypedQueryBlock{
		Comments: []string{"-- Users a narrowed wildcard grant still covers"},
		Query:    q.Build(),
	}
}

// buildListSubjectsDirectBlock builds the direct tuple lookup block for list_subjects.
func buildListSubjectsDirectBlock(plan ListPlan) TypedQueryBlock {
	q := Tuples(plan.DatabaseSchema, "t").
		ObjectType(plan.ObjectType).
		Relations(plan.RelationList...).
		Where(
			Eq{Left: Col{Table: "t", Column: "object_id"}, Right: ObjectID},
			Eq{Left: Col{Table: "t", Column: "subject_type"}, Right: Param("p_subject_type")},
			NoUserset{Source: Col{Table: "t", Column: "subject_id"}},
		).
		SelectCol("subject_id").
		Distinct()

	applyWildcardExclusion(q, plan, "t")
	applyExclusionPredicates(q, plan.Exclusions, plan.UseCTEExclusion)

	return TypedQueryBlock{
		Comments: []string{"-- Path 1: Direct tuple lookup with simple closure relations"},
		Query:    q.Build(),
	}
}

// buildTypedListSubjectsComplexClosureBlocks builds blocks for complex closure relations.
func buildTypedListSubjectsComplexClosureBlocks(plan ListPlan) []TypedQueryBlock {
	if len(plan.ComplexClosure) == 0 {
		return nil
	}

	blocks := make([]TypedQueryBlock, 0, len(plan.ComplexClosure))
	for _, rel := range plan.ComplexClosure {
		q := Tuples(plan.DatabaseSchema, "t").
			ObjectType(plan.ObjectType).
			Relations(rel).
			Where(
				Eq{Left: Col{Table: "t", Column: "object_id"}, Right: ObjectID},
				Eq{Left: Col{Table: "t", Column: "subject_type"}, Right: Param("p_subject_type")},
				NoUserset{Source: Col{Table: "t", Column: "subject_id"}},
				CheckPermission{
					Schema: plan.DatabaseSchema,
					Subject: SubjectRef{
						Type: Param("p_subject_type"),
						ID:   Col{Table: "t", Column: "subject_id"},
					},
					Relation:    rel,
					Object:      LiteralObject(plan.ObjectType, ObjectID),
					ExpectAllow: true,
					Graph:       plan.graph(),
				},
			).
			SelectCol("subject_id").
			Distinct()

		applyWildcardExclusion(q, plan, "t")
		applyExclusionPredicates(q, plan.Exclusions, plan.UseCTEExclusion)

		blocks = append(blocks, TypedQueryBlock{
			Comments: []string{"-- Complex closure: validate via the relation's check function"},
			Query:    q.Build(),
		})
	}

	return blocks
}

// buildListSubjectsComposedClosureBlocks builds blocks for composed closure relations.
// Calls list_subjects for each composed relation to get candidates.
// When validate is true and checkSubjectTypeExpr is non-empty, wraps with check_permission.
func buildListSubjectsComposedClosureBlocks(plan ListPlan, subjectTypeExpr, checkSubjectTypeExpr string, validate bool) ([]TypedQueryBlock, error) {
	if len(composedClosureRelations(plan.Analysis)) == 0 {
		return nil, nil
	}

	blocks := make([]TypedQueryBlock, 0, len(composedClosureRelations(plan.Analysis)))
	for _, rel := range composedClosureRelations(plan.Analysis) {
		funcCall := FunctionCallExpr{
			Schema: plan.DatabaseSchema,
			Name:   listSubjectsFunctionName(plan.ObjectType, rel),
			Args:   []Expr{ObjectID, Raw(subjectTypeExpr)},
			Alias:  "ics",
		}

		stmt := SelectStmt{
			ColumnExprs: []Expr{Col{Table: "ics", Column: "subject_id"}},
			FromExpr:    funcCall,
		}

		if validate && checkSubjectTypeExpr != "" {
			stmt.Distinct = true
			stmt.Where = CheckPermission{
				Schema:      plan.DatabaseSchema,
				Subject:     SubjectRef{Type: Raw(checkSubjectTypeExpr), ID: Col{Table: "ics", Column: "subject_id"}},
				Relation:    plan.Relation,
				Object:      LiteralObject(plan.ObjectType, ObjectID),
				ExpectAllow: true,
				Graph:       plan.graph(),
			}
		}

		blocks = append(blocks, TypedQueryBlock{
			Comments: []string{fmt.Sprintf("-- Compose with closure: %s", rel)},
			Query:    stmt,
		})
	}

	return blocks, nil
}

// buildListSubjectsUsersetPatternBlocks builds blocks for userset patterns in list_subjects.
func buildListSubjectsUsersetPatternBlocks(plan ListPlan) ([]TypedQueryBlock, error) {
	patterns := buildListUsersetPatternInputs(plan.Analysis)
	if len(patterns) == 0 {
		return nil, nil
	}

	blocks := make([]TypedQueryBlock, 0, len(patterns))
	for _, pattern := range patterns {
		var block TypedQueryBlock
		if pattern.IsComplex {
			block = buildListSubjectsComplexUsersetBlock(plan, pattern)
		} else {
			block = buildListSubjectsSimpleUsersetBlock(plan, pattern)
		}
		blocks = append(blocks, block)
	}

	return blocks, nil
}

// buildListSubjectsComplexUsersetBlock builds a block for complex userset patterns.
// Uses LATERAL join with userset's list_subjects function for userset-to-userset chains.
func buildListSubjectsComplexUsersetBlock(plan ListPlan, pattern listUsersetPatternInput) TypedQueryBlock {
	funcName := listSubjectsFunctionName(pattern.SubjectType, pattern.SubjectRelation)

	// For exclusions on LATERAL join blocks, we must check each returned subject
	// individually since the exclusion applies to the result (ls.subject_id), not the
	// userset tuple (t.subject_id). Use the exclusion config with the returned subject's
	// columns to build correct NOT EXISTS predicates.
	conditions := append([]Expr{
		Eq{Left: Col{Table: "t", Column: "object_type"}, Right: Lit(plan.ObjectType)},
		Eq{Left: Col{Table: "t", Column: "object_id"}, Right: ObjectID},
		In{Expr: Col{Table: "t", Column: "relation"}, Values: pattern.SourceRelations},
		Eq{Left: Col{Table: "t", Column: "subject_type"}, Right: Lit(pattern.SubjectType)},
		HasUserset{Source: Col{Table: "t", Column: "subject_id"}},
		Eq{
			Left:  UsersetRelation{Source: Col{Table: "t", Column: "subject_id"}},
			Right: Lit(pattern.SubjectRelation),
		},
	}, memberExclusionPredicates(plan, Col{Table: "ls", Column: "subject_id"})...)

	stmt := SelectStmt{
		Distinct:    true,
		ColumnExprs: []Expr{Col{Table: "ls", Column: "subject_id"}},
		FromExpr:    TableAs("", "melange_tuples", "t"),
		Joins: []JoinClause{{
			Type: "CROSS JOIN LATERAL",
			TableExpr: FunctionCallExpr{
				Schema: plan.DatabaseSchema,
				Name:   funcName,
				Args: []Expr{
					UsersetObjectID{Source: Col{Table: "t", Column: "subject_id"}},
					Param("p_subject_type"),
					Null{},
					Null{},
				},
				Alias: "ls",
			},
		}},
		Where: And(conditions...),
	}

	return TypedQueryBlock{
		Comments: []string{
			fmt.Sprintf("-- Via %s#%s (complex userset, LATERAL join)", pattern.SubjectType, pattern.SubjectRelation),
		},
		Query: stmt,
	}
}

// buildListSubjectsSimpleUsersetBlock builds a block for simple userset patterns.
// Uses JOIN with membership tuples to expand group membership.
func buildListSubjectsSimpleUsersetBlock(plan ListPlan, pattern listUsersetPatternInput) TypedQueryBlock {
	q := Tuples(plan.DatabaseSchema, "t").
		ObjectType(plan.ObjectType).
		Relations(pattern.SourceRelations...).
		Where(
			Eq{Left: Col{Table: "t", Column: "object_id"}, Right: ObjectID},
			Eq{Left: Col{Table: "t", Column: "subject_type"}, Right: Lit(pattern.SubjectType)},
			HasUserset{Source: Col{Table: "t", Column: "subject_id"}},
			Eq{
				Left:  UsersetRelation{Source: Col{Table: "t", Column: "subject_id"}},
				Right: Lit(pattern.SubjectRelation),
			},
		).
		JoinTuples("m",
			Eq{Left: Col{Table: "m", Column: "object_type"}, Right: Lit(pattern.SubjectType)},
			Eq{
				Left:  Col{Table: "m", Column: "object_id"},
				Right: UsersetObjectID{Source: Col{Table: "t", Column: "subject_id"}},
			},
			In{Expr: Col{Table: "m", Column: "relation"}, Values: pattern.SatisfyingRelations},
			Eq{Left: Col{Table: "m", Column: "subject_type"}, Right: Param("p_subject_type")},
			NoUserset{Source: Col{Table: "m", Column: "subject_id"}},
		).
		Select("m.subject_id").
		Distinct()

	applyWildcardExclusion(q, plan, "m")

	if pattern.IsClosurePattern && pattern.SourceRelation != "" {
		q.Where(CheckPermission{
			Schema: plan.DatabaseSchema,
			Subject: SubjectRef{
				Type: Param("p_subject_type"),
				ID:   Col{Table: "m", Column: "subject_id"},
			},
			Relation:    pattern.SourceRelation,
			Object:      LiteralObject(plan.ObjectType, ObjectID),
			ExpectAllow: true,
			Graph:       plan.graph(),
		})
	}

	// Exclusions apply to the returned member, not the userset tuple t.
	for _, pred := range memberExclusionPredicates(plan, Col{Table: "m", Column: "subject_id"}) {
		q.Where(pred)
	}

	return TypedQueryBlock{
		Comments: []string{
			fmt.Sprintf("-- Via %s#%s (simple userset, JOIN)", pattern.SubjectType, pattern.SubjectRelation),
		},
		Query: q.Build(),
	}
}

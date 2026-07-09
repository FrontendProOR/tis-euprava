package repository

import (
	"database/sql"

	"tis-euprava/zzs-statistika/internal/domain"

	"github.com/google/uuid"
)

type PostgresSurveyRepository struct {
	db *sql.DB
}

func NewPostgresSurveyRepository(db *sql.DB) *PostgresSurveyRepository {
	return &PostgresSurveyRepository{db: db}
}

var _ SurveyRepository = (*PostgresSurveyRepository)(nil)

func (r *PostgresSurveyRepository) CreateSurvey(survey *domain.Survey) error {
	_, err := r.db.Exec(`
		INSERT INTO surveys (id, title, description, status, created_by, created_at, closed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`,
		survey.ID,
		survey.Title,
		survey.Description,
		survey.Status,
		survey.CreatedBy,
		survey.CreatedAt,
		survey.ClosedAt,
	)
	return err
}

func (r *PostgresSurveyRepository) UpdateSurvey(survey *domain.Survey) error {
	_, err := r.db.Exec(`
		UPDATE surveys
		SET title = $1,
		    description = $2,
		    status = $3,
		    closed_at = $4
		WHERE id = $5
	`,
		survey.Title,
		survey.Description,
		survey.Status,
		survey.ClosedAt,
		survey.ID,
	)
	return err
}

func (r *PostgresSurveyRepository) FindSurveyByID(id string) (*domain.Survey, error) {
	var survey domain.Survey

	err := r.db.QueryRow(`
		SELECT id, title, description, status, created_by, created_at, closed_at
		FROM surveys
		WHERE id = $1
	`, id).Scan(
		&survey.ID,
		&survey.Title,
		&survey.Description,
		&survey.Status,
		&survey.CreatedBy,
		&survey.CreatedAt,
		&survey.ClosedAt,
	)
	if err != nil {
		return nil, err
	}

	return &survey, nil
}

func (r *PostgresSurveyRepository) ListSurveys() ([]domain.Survey, error) {
	rows, err := r.db.Query(`
		SELECT id, title, description, status, created_by, created_at, closed_at
		FROM surveys
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Survey
	for rows.Next() {
		var survey domain.Survey
		if err := rows.Scan(
			&survey.ID,
			&survey.Title,
			&survey.Description,
			&survey.Status,
			&survey.CreatedBy,
			&survey.CreatedAt,
			&survey.ClosedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, survey)
	}

	return list, rows.Err()
}

func (r *PostgresSurveyRepository) CloseSurvey(id string) error {
	_, err := r.db.Exec(`
		UPDATE surveys
		SET status = 'CLOSED', closed_at = NOW()
		WHERE id = $1
	`, id)
	return err
}

func (r *PostgresSurveyRepository) CreateQuestion(question *domain.SurveyQuestion) error {
	_, err := r.db.Exec(`
		INSERT INTO survey_questions (id, survey_id, text, type, required, order_index, options_json, min_value, max_value)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`,
		question.ID,
		question.SurveyID,
		question.Text,
		question.Type,
		question.Required,
		question.OrderIndex,
		toJSONString(question.Options),
		question.MinValue,
		question.MaxValue,
	)
	return err
}

func (r *PostgresSurveyRepository) ListQuestionsBySurveyID(surveyID string) ([]domain.SurveyQuestion, error) {
	rows, err := r.db.Query(`
		SELECT id, survey_id, text, type, required, order_index, options_json, min_value, max_value
		FROM survey_questions
		WHERE survey_id = $1
		ORDER BY order_index ASC
	`, surveyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.SurveyQuestion
	for rows.Next() {
		var q domain.SurveyQuestion
		var optionsJSON sql.NullString
		var minValue, maxValue sql.NullFloat64

		if err := rows.Scan(
			&q.ID,
			&q.SurveyID,
			&q.Text,
			&q.Type,
			&q.Required,
			&q.OrderIndex,
			&optionsJSON,
			&minValue,
			&maxValue,
		); err != nil {
			return nil, err
		}

		if optionsJSON.Valid && optionsJSON.String != "" {
			q.Options = parseJSONStringArray(optionsJSON.String)
		}
		if minValue.Valid {
			v := minValue.Float64
			q.MinValue = &v
		}
		if maxValue.Valid {
			v := maxValue.Float64
			q.MaxValue = &v
		}

		list = append(list, q)
	}

	return list, rows.Err()
}

func (r *PostgresSurveyRepository) CreateSample(sample *domain.SurveySample) error {
	_, err := r.db.Exec(`
		INSERT INTO survey_samples (id, survey_id, target_population, sample_size, selection_method, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`,
		sample.ID,
		sample.SurveyID,
		sample.TargetPopulation,
		sample.SampleSize,
		sample.SelectionMethod,
		sample.CreatedAt,
	)
	return err
}

func (r *PostgresSurveyRepository) UpdateSample(sample *domain.SurveySample) error {
	_, err := r.db.Exec(`
		UPDATE survey_samples
		SET target_population = $1,
		    sample_size = $2,
		    selection_method = $3
		WHERE id = $4
	`,
		sample.TargetPopulation,
		sample.SampleSize,
		sample.SelectionMethod,
		sample.ID,
	)
	return err
}

func (r *PostgresSurveyRepository) FindSampleBySurveyID(surveyID string) (*domain.SurveySample, error) {
	var sample domain.SurveySample

	err := r.db.QueryRow(`
		SELECT id, survey_id, target_population, sample_size, selection_method, created_at
		FROM survey_samples
		WHERE survey_id = $1
	`, surveyID).Scan(
		&sample.ID,
		&sample.SurveyID,
		&sample.TargetPopulation,
		&sample.SampleSize,
		&sample.SelectionMethod,
		&sample.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &sample, nil
}

func (r *PostgresSurveyRepository) ReplaceSegments(sampleID string, segments []domain.SampleSegment) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM sample_segments WHERE sample_id = $1`, sampleID); err != nil {
		return err
	}

	for _, segment := range segments {
		if _, err := tx.Exec(`
			INSERT INTO sample_segments (id, sample_id, name, description, criteria)
			VALUES ($1,$2,$3,$4,$5)
		`,
			segment.ID,
			sampleID,
			segment.Name,
			segment.Description,
			segment.Criteria,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresSurveyRepository) ListSegmentsBySampleID(sampleID string) ([]domain.SampleSegment, error) {
	rows, err := r.db.Query(`
		SELECT id, sample_id, name, description, criteria
		FROM sample_segments
		WHERE sample_id = $1
		ORDER BY name ASC
	`, sampleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.SampleSegment
	for rows.Next() {
		var segment domain.SampleSegment
		if err := rows.Scan(
			&segment.ID,
			&segment.SampleID,
			&segment.Name,
			&segment.Description,
			&segment.Criteria,
		); err != nil {
			return nil, err
		}
		list = append(list, segment)
	}

	return list, rows.Err()
}

func (r *PostgresSurveyRepository) ReplaceStrata(sampleID string, strata []domain.SampleStratum) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM sample_strata WHERE sample_id = $1`, sampleID); err != nil {
		return err
	}

	for _, stratum := range strata {
		if _, err := tx.Exec(`
			INSERT INTO sample_strata (id, sample_id, name, description, weight)
			VALUES ($1,$2,$3,$4,$5)
		`,
			stratum.ID,
			sampleID,
			stratum.Name,
			stratum.Description,
			stratum.Weight,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresSurveyRepository) ListStrataBySampleID(sampleID string) ([]domain.SampleStratum, error) {
	rows, err := r.db.Query(`
		SELECT id, sample_id, name, description, weight
		FROM sample_strata
		WHERE sample_id = $1
		ORDER BY name ASC
	`, sampleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.SampleStratum
	for rows.Next() {
		var stratum domain.SampleStratum
		if err := rows.Scan(
			&stratum.ID,
			&stratum.SampleID,
			&stratum.Name,
			&stratum.Description,
			&stratum.Weight,
		); err != nil {
			return nil, err
		}
		list = append(list, stratum)
	}

	return list, rows.Err()
}

func (r *PostgresSurveyRepository) SaveRepresentativenessChecks(sampleID string, checks []domain.RepresentativenessCheck) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM representativeness_checks WHERE sample_id = $1`, sampleID); err != nil {
		return err
	}

	for _, check := range checks {
		if _, err := tx.Exec(`
			INSERT INTO representativeness_checks
			(id, sample_id, metric_name, expected_value, actual_value, passed, checked_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
		`,
			check.ID,
			sampleID,
			check.MetricName,
			check.ExpectedValue,
			check.ActualValue,
			check.Passed,
			check.CheckedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresSurveyRepository) ListRepresentativenessChecks(sampleID string) ([]domain.RepresentativenessCheck, error) {
	rows, err := r.db.Query(`
		SELECT id, sample_id, metric_name, expected_value, actual_value, passed, checked_at
		FROM representativeness_checks
		WHERE sample_id = $1
		ORDER BY checked_at DESC
	`, sampleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.RepresentativenessCheck
	for rows.Next() {
		var check domain.RepresentativenessCheck
		if err := rows.Scan(
			&check.ID,
			&check.SampleID,
			&check.MetricName,
			&check.ExpectedValue,
			&check.ActualValue,
			&check.Passed,
			&check.CheckedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, check)
	}

	return list, rows.Err()
}

func (r *PostgresSurveyRepository) CreateEmailCampaign(campaign *domain.SurveyEmailCampaign) error {
	_, err := r.db.Exec(`
		INSERT INTO survey_email_campaigns (id, survey_id, subject, body, sent_count, sent_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`,
		campaign.ID,
		campaign.SurveyID,
		campaign.Subject,
		campaign.Body,
		campaign.SentCount,
		campaign.SentAt,
	)
	return err
}

func (r *PostgresSurveyRepository) ListEmailCampaignsBySurveyID(surveyID string) ([]domain.SurveyEmailCampaign, error) {
	rows, err := r.db.Query(`
		SELECT id, survey_id, subject, body, sent_count, sent_at
		FROM survey_email_campaigns
		WHERE survey_id = $1
		ORDER BY sent_at DESC
	`, surveyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.SurveyEmailCampaign
	for rows.Next() {
		var campaign domain.SurveyEmailCampaign
		if err := rows.Scan(
			&campaign.ID,
			&campaign.SurveyID,
			&campaign.Subject,
			&campaign.Body,
			&campaign.SentCount,
			&campaign.SentAt,
		); err != nil {
			return nil, err
		}
		list = append(list, campaign)
	}

	return list, rows.Err()
}

func (r *PostgresSurveyRepository) CreateResponse(response *domain.SurveyResponse) error {
	_, err := r.db.Exec(`
		INSERT INTO survey_responses (id, survey_id, anonymous_token, respondent_email, submitted_at, valid, anonymized)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`,
		response.ID,
		response.SurveyID,
		response.AnonymousToken,
		response.RespondentEmail,
		response.SubmittedAt,
		response.Valid,
		response.Anonymized,
	)
	return err
}

func (r *PostgresSurveyRepository) CreateAnswers(answers []domain.SurveyAnswer) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, answer := range answers {
		if _, err := tx.Exec(`
			INSERT INTO survey_answers (id, response_id, question_id, value)
			VALUES ($1,$2,$3,$4)
		`,
			answer.ID,
			answer.ResponseID,
			answer.QuestionID,
			answer.Value,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresSurveyRepository) ListResponsesBySurveyID(surveyID string) ([]domain.SurveyResponse, error) {
	rows, err := r.db.Query(`
		SELECT id, survey_id, anonymous_token, respondent_email, submitted_at, valid, anonymized
		FROM survey_responses
		WHERE survey_id = $1
		ORDER BY submitted_at DESC
	`, surveyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.SurveyResponse
	for rows.Next() {
		var response domain.SurveyResponse
		if err := rows.Scan(
			&response.ID,
			&response.SurveyID,
			&response.AnonymousToken,
			&response.RespondentEmail,
			&response.SubmittedAt,
			&response.Valid,
			&response.Anonymized,
		); err != nil {
			return nil, err
		}
		list = append(list, response)
	}

	return list, rows.Err()
}

func (r *PostgresSurveyRepository) HasParticipated(surveyID, userID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(`
		SELECT EXISTS (SELECT 1 FROM survey_participants WHERE survey_id = $1 AND user_id = $2)
	`, surveyID, userID).Scan(&exists)
	return exists, err
}

func (r *PostgresSurveyRepository) AddParticipant(surveyID, userID string) error {
	_, err := r.db.Exec(`
		INSERT INTO survey_participants (id, survey_id, user_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (survey_id, user_id) DO NOTHING
	`, uuid.NewString(), surveyID, userID)
	return err
}

func (r *PostgresSurveyRepository) ListParticipatedSurveyIDs(userID string) ([]string, error) {
	rows, err := r.db.Query(`
		SELECT survey_id FROM survey_participants WHERE user_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (r *PostgresSurveyRepository) ListAnswersByResponseID(responseID string) ([]domain.SurveyAnswer, error) {
	rows, err := r.db.Query(`
		SELECT id, response_id, question_id, value
		FROM survey_answers
		WHERE response_id = $1
	`, responseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.SurveyAnswer
	for rows.Next() {
		var answer domain.SurveyAnswer
		if err := rows.Scan(
			&answer.ID,
			&answer.ResponseID,
			&answer.QuestionID,
			&answer.Value,
		); err != nil {
			return nil, err
		}
		list = append(list, answer)
	}

	return list, rows.Err()
}
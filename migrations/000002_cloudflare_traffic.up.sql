CREATE TABLE IF NOT EXISTS statistics_country_traffics
(
    id           BIGSERIAL PRIMARY KEY,
    date         DATE        NOT NULL,
    country_code VARCHAR(10) NOT NULL,
    requests     BIGINT      NOT NULL,
    visits       BIGINT      NOT NULL
);

CREATE UNIQUE INDEX uq_statistics_country_traffics_date_country_code
    ON statistics_country_traffics (date, country_code);
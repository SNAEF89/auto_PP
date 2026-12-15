CREATE DATABASE inspection_db;
CREATE DATABASE conclusion_db;

\connect inspection_db

CREATE TABLE vehicles (
    id BIGSERIAL PRIMARY KEY,
    vin VARCHAR(17) NOT NULL UNIQUE,
    plate_number VARCHAR(15) NOT NULL,
    brand VARCHAR(50) NOT NULL,
    model VARCHAR(50) NOT NULL,
    CHECK (char_length(vin) = 17)
);

CREATE TABLE inspections (
    id BIGSERIAL PRIMARY KEY,
    vehicle_id BIGINT NOT NULL REFERENCES vehicles(id),

    brakes_ok BOOLEAN,
    steering_ok BOOLEAN,
    lights_ok BOOLEAN,
    tires_ok BOOLEAN,
    wipers_ok BOOLEAN,

    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,

    CHECK (
        (status = 'draft' AND completed_at IS NULL)
        OR
        (
            status = 'completed'
            AND completed_at IS NOT NULL
            AND brakes_ok IS NOT NULL
            AND steering_ok IS NOT NULL
            AND lights_ok IS NOT NULL
            AND tires_ok IS NOT NULL
            AND wipers_ok IS NOT NULL
        )
    )
);

\connect conclusion_db

CREATE TABLE conclusions (
    id BIGSERIAL PRIMARY KEY,
    inspection_id BIGINT NOT NULL UNIQUE,
    passed BOOLEAN NOT NULL,
    comment TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
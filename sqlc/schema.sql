-- Расширения (если требуются, например для UUID)
-- CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Таблица для пользователей системы
CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       username VARCHAR(50) UNIQUE NOT NULL,
                       password_hash TEXT NOT NULL,
                       email VARCHAR(100) UNIQUE NOT NULL,
                       role VARCHAR(50) NOT NULL, -- 'admin', 'accountant', 'chief_accountant', 'financial_analyst'
                       created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Таблица для контрагентов (поставщики, субподрядчики, заказчики)
CREATE TABLE counterparties (
                                id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                name VARCHAR(255) NOT NULL,
                                type VARCHAR(50) NOT NULL, -- 'supplier', 'subcontractor', 'customer', 'other'
                                inn VARCHAR(12) UNIQUE, -- ИНН, может быть null для физ. лиц или иностранных
                                kpp VARCHAR(9), -- КПП
                                legal_address TEXT,
                                phone VARCHAR(20),
                                email VARCHAR(100),
                                bank_details JSONB, -- Для гибкого хранения реквизитов, например: {"bank_name": "...", "bik": "...", "account": "..."}
                                contact_person VARCHAR(255),
                                created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                                updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Таблица для проектов (объектов строительства)
CREATE TABLE projects (
                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          name VARCHAR(255) NOT NULL,
                          description TEXT,
                          start_date DATE NOT NULL,
                          end_date DATE, -- Ожидаемая дата завершения
                          status VARCHAR(50) NOT NULL DEFAULT 'planned', -- 'planned', 'active', 'completed', 'archived'
                          budget_amount DECIMAL(18, 2) NOT NULL, -- Общий бюджет проекта
                          estimated_cost DECIMAL(18, 2), -- Сметная стоимость
                          customer_id UUID NOT NULL, -- Заказчик проекта
                          created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                          updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                          FOREIGN KEY (customer_id) REFERENCES counterparties(id)
);

-- Таблица для смет проекта (может быть несколько версий смет)
CREATE TABLE project_estimates (
                                   id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                   project_id UUID NOT NULL,
                                   version VARCHAR(50) NOT NULL,
                                   estimate_date DATE NOT NULL,
                                   total_amount DECIMAL(18, 2) NOT NULL,
                                   details JSONB, -- Детали сметы, например, статьи затрат
                                   created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                                   FOREIGN KEY (project_id) REFERENCES projects(id)
);

-- Таблица для учета затрат (общая)
CREATE TABLE expenses (
                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          project_id UUID, -- Может быть null для общих накладных расходов
                          counterparty_id UUID, -- Поставщик или субподрядчик
                          expense_type VARCHAR(50) NOT NULL, -- 'materials', 'subcontractor_services', 'salary', 'overhead', 'equipment'
                          description TEXT,
                          amount DECIMAL(18, 2) NOT NULL,
                          expense_date DATE NOT NULL,
                          document_ref VARCHAR(255), -- Номер документа (накладная, акт)
                          status VARCHAR(50) NOT NULL DEFAULT 'pending', -- 'pending', 'approved', 'paid', 'cancelled'
                          created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                          updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                          FOREIGN KEY (project_id) REFERENCES projects(id),
                          FOREIGN KEY (counterparty_id) REFERENCES counterparties(id)
);

-- Таблица для учета материалов (детализация затрат типа 'materials')
CREATE TABLE material_expenses (
                                   id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                   expense_id UUID NOT NULL,
                                   material_name VARCHAR(255) NOT NULL,
                                   unit VARCHAR(50) NOT NULL, -- 'кг', 'м3', 'шт'
                                   quantity DECIMAL(10, 2) NOT NULL,
                                   unit_price DECIMAL(10, 2) NOT NULL,
                                   created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                                   FOREIGN KEY (expense_id) REFERENCES expenses(id)
);

-- Таблица для учета заработной платы (детализация затрат типа 'salary')
CREATE TABLE payroll_expenses (
                                  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                  expense_id UUID NOT NULL,
                                  employee_name VARCHAR(255) NOT NULL,
                                  position VARCHAR(100),
                                  period_start DATE NOT NULL,
                                  period_end DATE NOT NULL,
                                  hourly_rate DECIMAL(10, 2),
                                  hours_worked DECIMAL(10, 2),
                                  salary_amount DECIMAL(18, 2) NOT NULL,
                                  created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                                  FOREIGN KEY (expense_id) REFERENCES expenses(id)
);

-- Таблица для учета доходов
CREATE TABLE revenues (
                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          project_id UUID NOT NULL,
                          customer_id UUID NOT NULL,
                          revenue_type VARCHAR(50) NOT NULL DEFAULT 'work_completion', -- 'work_completion', 'advance_payment'
                          description TEXT,
                          amount DECIMAL(18, 2) NOT NULL,
                          revenue_date DATE NOT NULL,
                          invoice_ref VARCHAR(255) UNIQUE, -- Номер счета или акта
                          payment_status VARCHAR(50) NOT NULL DEFAULT 'unpaid', -- 'unpaid', 'partially_paid', 'paid', 'cancelled'
                          paid_amount DECIMAL(18, 2) DEFAULT 0.00,
                          created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                          updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                          FOREIGN KEY (project_id) REFERENCES projects(id),
                          FOREIGN KEY (customer_id) REFERENCES counterparties(id)
);

-- Таблица для платежей (входящие и исходящие)
CREATE TABLE payments (
                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          transaction_type VARCHAR(50) NOT NULL, -- 'incoming', 'outgoing'
                          amount DECIMAL(18, 2) NOT NULL,
                          payment_date DATE NOT NULL,
                          description TEXT,
                          related_to_id UUID, -- ID связанного документа (expense_id, revenue_id)
                          related_to_type VARCHAR(50), -- 'expense', 'revenue'
                          counterparty_id UUID, -- Кто платит/кому платят
                          bank_account VARCHAR(50), -- Наш банковский счет
                          created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                          FOREIGN KEY (counterparty_id) REFERENCES counterparties(id)
);

-- Таблица для проводок (бухгалтерский журнал)
CREATE TABLE journal_entries (
                                 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                 entry_date DATE NOT NULL,
                                 description TEXT,
                                 debit_account VARCHAR(100) NOT NULL,
                                 credit_account VARCHAR(100) NOT NULL,
                                 amount DECIMAL(18, 2) NOT NULL,
                                 source_document_id UUID, -- ID документа-основания (expense, revenue, payment)
                                 source_document_type VARCHAR(50), -- 'expense', 'revenue', 'payment'
                                 created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                                 created_by UUID NOT NULL,
                                 FOREIGN KEY (created_by) REFERENCES users(id)
);

-- Таблица для аудита действий пользователей
CREATE TABLE user_actions_log (
                                  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                  user_id UUID NOT NULL,
                                  action_type VARCHAR(100) NOT NULL, -- 'create', 'update', 'delete', 'login'
                                  entity_type VARCHAR(100), -- 'project', 'expense', 'user'
                                  entity_id UUID, -- ID сущности, над которой было произведено действие
                                  details JSONB, -- Дополнительные детали, например, старые/новые значения
                                  action_timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                                  FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Добавление индексов для ускорения запросов
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_counterparties_name ON counterparties(name);
CREATE INDEX idx_counterparties_inn ON counterparties(inn);
CREATE INDEX idx_projects_name ON projects(name);
CREATE INDEX idx_projects_customer_id ON projects(customer_id);
CREATE INDEX idx_expenses_project_id ON expenses(project_id);
CREATE INDEX idx_expenses_counterparty_id ON expenses(counterparty_id);
CREATE INDEX idx_expenses_date ON expenses(expense_date);
CREATE INDEX idx_revenues_project_id ON revenues(project_id);
CREATE INDEX idx_revenues_customer_id ON revenues(customer_id);
CREATE INDEX idx_revenues_date ON revenues(revenue_date);
CREATE INDEX idx_payments_date ON payments(payment_date);
CREATE INDEX idx_journal_entries_date ON journal_entries(entry_date);
CREATE INDEX idx_journal_entries_created_by ON journal_entries(created_by);
CREATE INDEX idx_user_actions_log_user_id ON user_actions_log(user_id);

-- Триггеры для автоматического обновления `updated_at`
CREATE OR REPLACE FUNCTION update_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_users_timestamp
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER update_counterparties_timestamp
    BEFORE UPDATE ON counterparties
    FOR EACH ROW
    EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER update_projects_timestamp
    BEFORE UPDATE ON projects
    FOR EACH ROW
    EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER update_expenses_timestamp
    BEFORE UPDATE ON expenses
    FOR EACH ROW
    EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER update_revenues_timestamp
    BEFORE UPDATE ON revenues
    FOR EACH ROW
    EXECUTE FUNCTION update_timestamp();
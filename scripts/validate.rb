#!/usr/bin/env ruby
# frozen_string_literal: true

# Local validation for the aegis-project control repository.
# Deliberately dependency-free: Ruby ships Psych (YAML) and JSON.
# It checks structure and consistency, not prose quality.

require 'yaml'
require 'json'
require 'date'
require 'pathname'

ROOT = Pathname.new(__dir__).join('..').expand_path
ERRORS = []
CHECKS = []

def check(name)
  yield
  CHECKS << name
rescue StandardError => e
  ERRORS << "#{name}: #{e.message}"
end

def assert(condition, message)
  raise message unless condition
end

STATUSES = [
  'Proposed', 'Awaiting approval', 'Ready', 'In progress', 'In review',
  'Fix required', 'Blocked', 'Verified', 'Done', 'Deferred'
].freeze

APPROVAL_STATUSES = [
  'Not requested', 'Awaiting approval', 'Approved', 'Rejected', 'Revoked', 'Superseded'
].freeze

PHASES = %w[G0 G1 G2 G3 G4 G5].freeze

REPOS = %w[aegis-project aegis-api aegis-shipment aegis-infrastructure aegis-gitops].freeze

REQUIRED = %w[id title phase status owner_role major_task approval acceptance next_action].freeze

check('tasks.yaml parses and conforms') do
  doc = YAML.safe_load(ROOT.join('coordination/tasks.yaml').read, permitted_classes: [Date], aliases: false)
  assert(doc.is_a?(Hash), 'root must be a mapping')
  tasks = doc['tasks']
  assert(tasks.is_a?(Array), '"tasks" must be a list')
  ids = tasks.map { |t| t['id'] }

  dups = ids.group_by { |i| i }.select { |_, v| v.length > 1 }.keys
  assert(dups.empty?, "duplicate task ids: #{dups}")

  tasks.each do |t|
    REQUIRED.each do |k|
      assert(t.key?(k), "#{t['id'] || '(no id)'} missing required key #{k}")
    end
    assert(t['id'].match?(/\AAEGIS-\d{3}[a-z]?\z/), "bad id #{t['id']}")
    assert(PHASES.include?(t['phase']), "#{t['id']} bad phase #{t['phase']}")
    assert(STATUSES.include?(t['status']), "#{t['id']} bad status #{t['status']}")
    assert([true, false].include?(t['major_task']), "#{t['id']} major_task must be boolean")
    assert(t['acceptance'].is_a?(Array) && !t['acceptance'].empty?, "#{t['id']} needs acceptance criteria")

    approval = t['approval']
    assert(approval.is_a?(Hash), "#{t['id']} approval must be a mapping")
    assert(APPROVAL_STATUSES.include?(approval['status']), "#{t['id']} bad approval status #{approval['status']}")
    if %w[Approved Rejected].include?(approval['status'])
      assert(approval['date'], "#{t['id']} approved/rejected without a date")
      assert(approval['reference'], "#{t['id']} approved/rejected without a reference")
    end

    Array(t['dependencies']).each do |dep|
      assert(ids.include?(dep), "#{t['id']} depends on unknown task #{dep}")
    end

    Array(t['repositories']).each do |r|
      assert(REPOS.include?(r), "#{t['id']} unknown repository #{r}")
    end

    # A task cannot be Ready or In progress without an approval when it is major.
    if t['major_task'] && %w[Ready "In progress"].include?(t['status'])
      assert(approval['status'] == 'Approved', "#{t['id']} is #{t['status']} but not approved")
    end

    assert(t['retry_count'].to_i <= 2, "#{t['id']} retry_count above the two-attempt limit") if t.key?('retry_count')
  end

  # Done tasks must carry evidence.
  tasks.select { |t| t['status'] == 'Done' }.each do |t|
    assert(t['evidence'].is_a?(Array) && !t['evidence'].empty?, "#{t['id']} is Done without evidence")
  end
end

check('repositories.yaml matches the approved set') do
  doc = YAML.safe_load(ROOT.join('coordination/repositories.yaml').read, permitted_classes: [Date], aliases: false)
  names = doc['repositories'].map { |r| r['name'] }.sort
  assert(names == REPOS.sort, "repository set #{names} does not match the approved five")
  doc['repositories'].each do |r|
    assert(r['visibility'] == 'private', "#{r['name']} is not private")
    assert(r['owner'] == 'zenops-labs', "#{r['name']} owner is not zenops-labs")
  end
end

check('JSON files parse') do
  %w[coordination/task-schema.json skills-lock.json].each do |f|
    JSON.parse(ROOT.join(f).read)
  end
end

check('relative markdown links resolve') do
  missing = []
  Pathname.glob(ROOT.join('**/*.md')).each do |md|
    next if md.to_s.include?('/node_modules/') || md.to_s.include?('/.git/')

    md.read.scan(/\[[^\]]*\]\(([^)]+)\)/).flatten.each do |target|
      next if target.start_with?('http://', 'https://', 'mailto:', '#')

      path = target.split('#').first
      next if path.nil? || path.empty?

      resolved = md.dirname.join(path).cleanpath
      missing << "#{md.relative_path_from(ROOT)} -> #{target}" unless resolved.exist?
    end
  end
  assert(missing.empty?, "broken links:\n  #{missing.uniq.join("\n  ")}")
end

check('no obvious secret or state artefacts tracked') do
  forbidden = [
    /\.tfstate$/, /\.tfstate\.backup$/, /\.tfplan$/, /\.auto\.tfvars$/,
    %r{(^|/)\.env$}, /credentials$/, /\.pem$/, /kubeconfig$/, /\.p12$/
  ]
  bad = Pathname.glob(ROOT.join('**/*')).select(&:file?).reject do |p|
    p.to_s.include?('/.git/')
  end.select do |p|
    rel = p.relative_path_from(ROOT).to_s
    forbidden.any? { |re| rel.match?(re) }
  end
  assert(bad.empty?, "forbidden files present: #{bad.map { |p| p.relative_path_from(ROOT) }.join(', ')}")
end

puts "checks run: #{CHECKS.length}"
CHECKS.each { |c| puts "  ok  #{c}" }

if ERRORS.empty?
  puts 'validation passed'
  exit 0
else
  warn "\nvalidation failed:"
  ERRORS.each { |e| warn "  FAIL #{e}" }
  exit 1
end

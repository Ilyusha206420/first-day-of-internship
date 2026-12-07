function MmpiChart({ metrics, profile }) {
  const validityScales = ['L', 'F', 'K'].map((label) => {
    const metric = metrics?.find((item) => item.label === label);
    return { label, value: Number(metric?.value) };
  });
  const clinicalLabels = profile?.labels || [];
  const clinicalValues = profile?.values || [];
  if (
    validityScales.some((scale) => !Number.isFinite(scale.value)) ||
    clinicalLabels.length < 2 ||
    clinicalLabels.length !== clinicalValues.length ||
    clinicalValues.some((value) => !Number.isFinite(value))
  ) {
    return null;
  }

  const width = 620;
  const height = 320;
  const plotLeft = 42;
  const plotRight = 610;
  const plotTop = 10;
  const plotBottom = 280;
  const plotHeight = plotBottom - plotTop;
  const yFor = (value) => plotBottom - (value / 90) * plotHeight;
  const validityXs = [90, 135, 180];
  const clinicalXs = clinicalValues.map(
    (_, index) => 260 + (index * (plotRight - 260)) / (clinicalValues.length - 1),
  );
  const validityPoints = validityScales.map((scale, index) => `${validityXs[index]},${yFor(scale.value)}`);
  const clinicalPoints = clinicalValues.map((value, index) => `${clinicalXs[index]},${yFor(value)}`);
  const validitySummary = validityScales.map((scale) => `${scale.label}-${scale.value}`).join(' ');
  const clinicalSummary = clinicalLabels
    .map((label, index) => `${label}(${clinicalValues[index]})`)
    .join('; ');

  return (
    <>
      <p>{validitySummary}</p>
      <p>{clinicalSummary}</p>
      <figure>
      <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label="График MMPI">
        <line x1={plotLeft} x2={plotLeft} y1={plotTop} y2={plotBottom} stroke="#888" />
        <line x1={plotLeft} x2={plotRight} y1={plotBottom} y2={plotBottom} stroke="#888" />
        {Array.from({ length: 10 }, (_, index) => 90 - index * 10).map((value) => {
          const y = yFor(value);
          return (
            <g key={value}>
              <line x1={plotLeft - 4} x2={plotLeft} y1={y} y2={y} stroke="#888" />
              <text x={plotLeft - 8} y={y + 4} textAnchor="end">{value}</text>
            </g>
          );
        })}
        {[50, 70].map((value) => {
          const y = yFor(value);
          return <line key={value} x1={plotLeft} x2={plotRight} y1={y} y2={y} stroke="red" />;
        })}
        <line x1="222" x2="222" y1={plotTop} y2={plotBottom} stroke="#bbb" />
        <polyline fill="none" points={validityPoints.join(' ')} stroke="#ed7d31" strokeWidth="2" />
        <polyline fill="none" points={clinicalPoints.join(' ')} stroke="#4472c4" strokeWidth="2" />
        {validityScales.map((scale, index) => (
          <text key={scale.label} x={validityXs[index]} y={plotBottom + 24} textAnchor="middle">
            {scale.label}
          </text>
        ))}
        {clinicalLabels.map((label, index) => (
          <text key={label} x={clinicalXs[index]} y={plotBottom + 24} textAnchor="middle">
            {label}
          </text>
        ))}
      </svg>
      </figure>
    </>
  );
}

function AssessmentResult({ test }) {
  const result = test?.result;
  if (!result) {
    return null;
  }

  const isMmpi = test.id === 'mmpi';
  const seriesText = result.series?.labels?.map((label, index) => (
    `${label}: ${result.series.values[index]}${result.series.unit ? ` ${result.series.unit}` : ''}`
  )).join(' · ');

  return (
    <article>
      <p><strong>NPC: {test.title}</strong></p>
      {isMmpi ? (
        <MmpiChart metrics={result.metrics} profile={result.profile} />
      ) : (
        <>
          {result.metrics?.map((metric) => (
            <p key={metric.label}><strong>{metric.label}:</strong> {metric.value}</p>
          ))}
          {seriesText && <p>{seriesText}</p>}
          {result.observations?.map((observation) => <p key={observation}>{observation}</p>)}
        </>
      )}
    </article>
  );
}

export default AssessmentResult;
